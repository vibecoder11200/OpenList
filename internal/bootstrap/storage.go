package bootstrap

import (
	"context"
	"strings"
	"sync"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
)

// storageLoadConcurrency bounds how many storages initialize at the same time.
// Each MediaFire Init mints a session token over the network, so raising this
// shortens startup but multiplies the login burst from one IP; the farm has
// been flagged before for logging in too fast.
const storageLoadConcurrency = 3

func LoadStorages() {
	storages, err := db.GetEnabledStorages()
	if err != nil {
		utils.Log.Fatalf("failed get enabled storages: %+v", err)
	}
	go func(storages []model.Storage) {
		loadStorages(storages, op.LoadStorage, storageLoadConcurrency)
		conf.SendStoragesLoadedSignal()
	}(storages)
}

// loadStorages loads storages in two phases. Everything that is not a `ref:`
// storage runs concurrently, then the reference storages run one by one in
// their configured order: initStorage resolves a reference by mount path, so
// the referenced storage must already be in memory.
func loadStorages(storages []model.Storage, load func(context.Context, model.Storage) error, concurrency int) {
	direct := make([]model.Storage, 0, len(storages))
	refs := make([]model.Storage, 0, 4)
	for _, storage := range storages {
		if isReferenceStorage(storage) {
			refs = append(refs, storage)
		} else {
			direct = append(direct, storage)
		}
	}
	loadConcurrently(direct, load, concurrency)
	for _, storage := range refs {
		loadStorage(storage, load)
	}
}

func isReferenceStorage(storage model.Storage) bool {
	return strings.HasPrefix(strings.TrimSpace(storage.Remark), "ref:/")
}

func loadConcurrently(storages []model.Storage, load func(context.Context, model.Storage) error, concurrency int) {
	if concurrency < 1 {
		concurrency = 1
	}
	sem := make(chan struct{}, concurrency)
	var wg sync.WaitGroup
	for i := range storages {
		wg.Add(1)
		sem <- struct{}{}
		go func(storage model.Storage) {
			defer wg.Done()
			defer func() { <-sem }()
			loadStorage(storage, load)
		}(storages[i])
	}
	wg.Wait()
}

func loadStorage(storage model.Storage, load func(context.Context, model.Storage) error) {
	if err := load(context.Background(), storage); err != nil {
		utils.Log.Errorf("failed load storage: [%s], driver: [%s]: %+v",
			storage.MountPath, storage.Driver, err)
		return
	}
	utils.Log.Infof("success load storage: [%s], driver: [%s], order: [%d]",
		storage.MountPath, storage.Driver, storage.Order)
}

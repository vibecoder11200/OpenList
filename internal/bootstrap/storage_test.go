package bootstrap

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/model"
)

type loadRecorder struct {
	mu             sync.Mutex
	order          []string
	inFlight       int
	maxInFlight    int
	refInFlight    int
	maxRefInFlight int
	delay          time.Duration
}

func (r *loadRecorder) load(_ context.Context, storage model.Storage) error {
	r.mu.Lock()
	r.inFlight++
	if r.inFlight > r.maxInFlight {
		r.maxInFlight = r.inFlight
	}
	if isReferenceStorage(storage) {
		r.refInFlight++
		if r.refInFlight > r.maxRefInFlight {
			r.maxRefInFlight = r.refInFlight
		}
	}
	r.order = append(r.order, storage.MountPath)
	r.mu.Unlock()

	time.Sleep(r.delay)

	r.mu.Lock()
	r.inFlight--
	if isReferenceStorage(storage) {
		r.refInFlight--
	}
	r.mu.Unlock()
	return nil
}

func (r *loadRecorder) indexOf(mountPath string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, path := range r.order {
		if path == mountPath {
			return i
		}
	}
	return -1
}

func TestLoadStoragesLoadsReferencesAfterTheirTargets(t *testing.T) {
	storages := []model.Storage{
		{MountPath: "/ref-one", Remark: "ref:/target-one"},
		{MountPath: "/target-one"},
		{MountPath: "/ref-two", Remark: "ref:/target-two\nfolder"},
		{MountPath: "/target-two"},
	}
	recorder := &loadRecorder{}

	loadStorages(storages, recorder.load, 3)

	for _, pair := range [][2]string{
		{"/target-one", "/ref-one"},
		{"/target-two", "/ref-two"},
	} {
		target, ref := recorder.indexOf(pair[0]), recorder.indexOf(pair[1])
		if target < 0 || ref < 0 {
			t.Fatalf("missing mount in load order: %v", recorder.order)
		}
		if target > ref {
			t.Fatalf("%s loaded at %d, before its target %s at %d", pair[1], ref, pair[0], target)
		}
	}
}

func TestLoadStoragesBoundsConcurrency(t *testing.T) {
	storages := make([]model.Storage, 0, 20)
	for i := 0; i < 20; i++ {
		storages = append(storages, model.Storage{MountPath: fmt.Sprintf("/mf/mf%d", i)})
	}
	recorder := &loadRecorder{delay: 10 * time.Millisecond}

	loadStorages(storages, recorder.load, 3)

	if len(recorder.order) != len(storages) {
		t.Fatalf("loaded %d storages, want %d", len(recorder.order), len(storages))
	}
	if recorder.maxInFlight > 3 {
		t.Fatalf("ran %d loads at once, cap is 3", recorder.maxInFlight)
	}
	if recorder.maxInFlight < 2 {
		t.Fatalf("ran %d loads at once, expected the loader to overlap", recorder.maxInFlight)
	}
}

func TestLoadStoragesLoadsReferencesSequentially(t *testing.T) {
	storages := []model.Storage{
		{MountPath: "/ref-a", Remark: "ref:/target"},
		{MountPath: "/ref-b", Remark: "ref:/target"},
		{MountPath: "/ref-c", Remark: "ref:/target"},
		{MountPath: "/target"},
	}
	recorder := &loadRecorder{delay: 10 * time.Millisecond}

	loadStorages(storages, recorder.load, 3)

	if recorder.maxRefInFlight != 1 {
		t.Fatalf("ran %d reference loads at once, references must stay sequential", recorder.maxRefInFlight)
	}
	if got, want := recorder.order[len(recorder.order)-3:], []string{"/ref-a", "/ref-b", "/ref-c"}; fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("reference order = %v, want %v", got, want)
	}
}

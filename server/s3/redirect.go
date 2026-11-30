// Credits: https://pkg.go.dev/github.com/rclone/rclone@v1.65.2/cmd/serve/s3
// Package s3 implements a fake s3 server for openlist
package s3

import (
	"context"
	"net/http"
	"path"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/fs"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/vibecoder11200/gofakes3/signature"
)

func redirectHandler(next http.Handler, authPairs map[string]string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, ok := directObjectURL(r, authPairs); ok {
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Cache-Control", "max-age=0, no-cache, no-store, must-revalidate")
			w.Header().Set("Location", u)
			w.WriteHeader(http.StatusFound)
			return
		}
		// Uploads are never redirected. An S3 SDK cannot replay a PUT body
		// across a 307: aws-sdk-go-v2 returns the redirect as an error and
		// resends nothing, so the object would sit at the provider with no
		// finalize record behind it. PUTs keep going through the spooled
		// async-finalize path instead.
		next.ServeHTTP(w, r)
	})
}

func directObjectURL(r *http.Request, authPairs map[string]string) (string, bool) {
	if r.Method != http.MethodGet {
		return "", false
	}
	if hasNonObjectQuery(r) || !s3RequestAuthorized(r, authPairs) {
		return "", false
	}
	bucketName, objectName, ok := parseObjectPath(r.URL.Path)
	if !ok {
		return "", false
	}
	bucket, err := getBucketByName(bucketName)
	if err != nil {
		return "", false
	}
	reqPath := path.Join(bucket.Path, objectName)
	meta, _ := op.GetNearestMeta(reqPath)
	ctx := context.WithValue(r.Context(), conf.MetaKey, meta)
	storage, err := fs.GetStorage(reqPath, &fs.GetStoragesArgs{})
	if err != nil || common.ShouldProxy(storage, path.Base(reqPath)) {
		return "", false
	}
	link, file, err := fs.Link(ctx, reqPath, model.LinkArgs{
		IP:       utils.ClientIP(r),
		Header:   r.Header,
		Redirect: true,
	})
	if err != nil {
		return "", false
	}
	defer link.Close()
	// Headers the driver requires cannot survive a redirect, so such links
	// stream through the gateway instead of being redirected to.
	if file == nil || file.IsDir() || link.URL == "" || link.RangeReader != nil || len(link.Header) > 0 {
		return "", false
	}
	return link.URL, true
}

func parseObjectPath(rawPath string) (bucket, object string, ok bool) {
	parts := strings.SplitN(strings.TrimPrefix(rawPath, "/"), "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}

// hasNonObjectQuery reports whether the request carries a query parameter that
// makes gofakes3 route it to a sub-resource handler instead of plain object
// download (see gofakes3 routing.go). Only those keys force server-side
// handling; every other query parameter (response-content-disposition,
// response-content-type, etc.) is irrelevant to route selection and must not
// block a direct redirect.
func hasNonObjectQuery(r *http.Request) bool {
	query := r.URL.Query()
	for _, key := range []string{"uploadId", "uploads", "versioning", "versions", "location"} {
		if _, ok := query[key]; ok {
			return true
		}
	}
	if versionID := query.Get("versionId"); versionID != "" && versionID != "null" {
		return true
	}
	return false
}

func s3RequestAuthorized(r *http.Request, authPairs map[string]string) bool {
	if len(authPairs) == 0 {
		return true
	}
	// Verify against the keys this server was configured with. V4SignVerify and
	// V2SignVerify read the signature package's process-wide key store, which
	// gofakes3 never writes (keys are kept per instance), so they always
	// returned InvalidAccessKeyId and the 302/307 direct-transfer redirects
	// never ran. Same V4-then-V2 order the auth middleware uses.
	lookup := func(accessKey string) (string, bool) {
		secret, ok := authPairs[accessKey]
		return secret, ok
	}
	result := signature.V4SignVerifyWithLookup(r, lookup)
	if result == signature.ErrUnsupportAlgorithm {
		result = signature.V2SignVerifyWithLookup(r, lookup)
	}
	return result == signature.ErrNone
}

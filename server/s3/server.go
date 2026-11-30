// Credits: https://pkg.go.dev/github.com/rclone/rclone@v1.65.2/cmd/serve/s3
// Package s3 implements a fake s3 server for openlist
package s3

import (
	"context"
	"math/rand"
	"net/http"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/vibecoder11200/gofakes3"
)

// Make a new S3 Server to serve the remote
func NewServer(ctx context.Context) (h http.Handler, err error) {
	var newLogger logger
	authPairs := authlistResolver()
	faker := gofakes3.New(
		newBackend(),
		// gofakes3.WithHostBucket(!opt.pathBucketMode),
		gofakes3.WithLogger(newLogger),
		gofakes3.WithRequestID(rand.Uint64()),
		gofakes3.WithoutVersioning(),
		gofakes3.WithV4Auth(authPairs),
		gofakes3.WithIntegrityCheck(true), // Check Content-MD5 if supplied
	)

	return readinessHandler(redirectHandler(rangeStatusHandler(faker.Server()), authPairs)), nil
}

// readinessHandler refuses requests until every storage has finished loading.
//
// The S3 gateway listens as soon as the process starts, while storages load in
// the background; with hundreds of them that window lasts minutes. Requests
// served inside it ran against a half-built registry: an upload was answered
// with 200 and then vanished because its finalize could not resolve the alias,
// and a delete of a healthy path failed with 500. A retryable 503 keeps the
// client honest, and S3 clients already back off on it.
func readinessHandler(next http.Handler) http.Handler {
	const body = `<?xml version="1.0" encoding="UTF-8"?>` +
		`<Error><Code>ServiceUnavailable</Code>` +
		`<Message>Storage initialization is still running, retry shortly.</Message></Error>`
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !conf.StoragesLoaded {
			w.Header().Set("Content-Type", "application/xml")
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(body))
			return
		}
		next.ServeHTTP(w, r)
	})
}

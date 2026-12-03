// Package api is the S3 HTTP layer: routing, handlers and XML.
package api

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/Harry9321/Omy/internal/config"
	"github.com/Harry9321/Omy/internal/metadata"
	"github.com/Harry9321/Omy/internal/storage"
)

// Metadata is what the handlers need from the metadata store. Defined here, by the consumer
// (ADR 0003 update), so the cluster layer can later provide an implementation that goes through Raft.
type Metadata interface {
	CreateBucket(name, ownerID string) error
	GetBucket(name string) (metadata.Bucket, error)
	ListBuckets(ownerID string) ([]metadata.Bucket, error)
	DeleteBucket(name string) error
	PutObject(o metadata.Object) (oldBlobID string, err error)
	GetObject(bucket, key string) (metadata.Object, error)
	DeleteObject(bucket, key string) (blobID string, err error)
	ListObjects(bucket string, q metadata.ListQuery) (metadata.ListResult, error)
}

// defaultOwner owns everything until Phase 2 resolves the owner from the access key.
const defaultOwner = "default"

type Server struct {
	meta  Metadata
	blobs *storage.Store
	cfg   config.Config
}

func New(meta Metadata, blobs *storage.Store, cfg config.Config) *Server {
	return &Server{meta, blobs, cfg}
}

// Subresources we do not implement yet; answered with NotImplemented instead of being mistaken for plain operations.
var unsupported = []string{"acl", "tagging", "versioning", "versions", "uploads", "uploadId", "policy", "cors", "lifecycle", "delete"}

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)

// ServeHTTP routes by hand instead of http.ServeMux, which would clean "//" and ".." out of object keys.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" {
		_, _ = w.Write([]byte("ok\n"))
		return
	}
	bucket, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	q := r.URL.Query()
	for _, sub := range unsupported {
		if q.Has(sub) {
			writeErr(w, r, "NotImplemented", "operation not supported: "+sub)
			return
		}
	}
	switch {
	case bucket == "":
		if r.Method == http.MethodGet {
			s.listBuckets(w, r)
			return
		}
	case key == "":
		switch r.Method {
		case http.MethodPut:
			s.createBucket(w, r, bucket)
			return
		case http.MethodDelete:
			s.deleteBucket(w, r, bucket)
			return
		case http.MethodHead:
			s.headBucket(w, r, bucket)
			return
		case http.MethodGet:
			if q.Has("location") {
				s.location(w, r, bucket)
			} else {
				s.listObjects(w, r, bucket)
			}
			return
		}
	default:
		switch r.Method {
		case http.MethodPut:
			s.putObject(w, r, bucket, key)
			return
		case http.MethodGet, http.MethodHead:
			s.getObject(w, r, bucket, key)
			return
		case http.MethodDelete:
			s.deleteObject(w, r, bucket, key)
			return
		}
	}
	writeErr(w, r, "MethodNotAllowed", "method not allowed")
}

// fail turns a store error into an S3 error response.
func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, metadata.ErrNoSuchBucket):
		writeErr(w, r, "NoSuchBucket", "The specified bucket does not exist")
	case errors.Is(err, metadata.ErrNoSuchKey):
		writeErr(w, r, "NoSuchKey", "The specified key does not exist")
	case errors.Is(err, metadata.ErrBucketNotEmpty):
		writeErr(w, r, "BucketNotEmpty", "The bucket you tried to delete is not empty")
	default:
		writeErr(w, r, "InternalError", "internal error")
	}
}

package api

import (
	"bytes"
	"crypto/md5" //nolint:gosec // MD5 is the S3 ETag
	"encoding/base64"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Harry9321/Omy/internal/metadata"
)

func isoTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

func (s *Server) listBuckets(w http.ResponseWriter, r *http.Request) {
	bs, err := s.meta.ListBuckets(defaultOwner)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	res := listAllMyBuckets{Xmlns: s3NS, Owner: owner{ID: defaultOwner, DisplayName: defaultOwner}}
	for _, b := range bs {
		res.Buckets = append(res.Buckets, bucketEntry{b.Name, isoTime(b.CreatedAt)})
	}
	writeXML(w, http.StatusOK, res)
}

func (s *Server) createBucket(w http.ResponseWriter, r *http.Request, name string) {
	if !bucketName.MatchString(name) {
		writeErr(w, r, "InvalidBucketName", "The specified bucket is not valid")
		return
	}
	switch err := s.meta.CreateBucket(name, defaultOwner); {
	case errors.Is(err, metadata.ErrBucketExists):
		writeErr(w, r, "BucketAlreadyOwnedByYou", "Your previous request to create the named bucket succeeded and you already own it")
	case err != nil:
		s.fail(w, r, err)
	default:
		w.Header().Set("Location", "/"+name)
		w.WriteHeader(http.StatusOK)
	}
}

func (s *Server) deleteBucket(w http.ResponseWriter, r *http.Request, name string) {
	if err := s.meta.DeleteBucket(name); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) headBucket(w http.ResponseWriter, r *http.Request, name string) {
	if _, err := s.meta.GetBucket(name); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Server) location(w http.ResponseWriter, r *http.Request, name string) {
	if _, err := s.meta.GetBucket(name); err != nil {
		s.fail(w, r, err)
		return
	}
	writeXML(w, http.StatusOK, locationConstraint{Xmlns: s3NS, Value: s.cfg.Region})
}

func (s *Server) putObject(w http.ResponseWriter, r *http.Request, bucket, key string) {
	if r.Header.Get("x-amz-copy-source") != "" {
		writeErr(w, r, "NotImplemented", "CopyObject is not supported yet")
		return
	}
	if len(key) > 1024 {
		writeErr(w, r, "KeyTooLongError", "Your key is too long")
		return
	}
	if _, err := s.meta.GetBucket(bucket); err != nil {
		s.fail(w, r, err)
		return
	}
	var body io.Reader = r.Body
	// aws-cli/boto3 may send the body as aws-chunked; unwrap it. Chunk signatures and trailers are not verified yet (Phase 2).
	if strings.HasPrefix(r.Header.Get("x-amz-content-sha256"), "STREAMING-") {
		body = httputil.NewChunkedReader(body)
	}
	small := s.cfg.SmallFileMax
	head, err := io.ReadAll(io.LimitReader(body, small+1))
	if err != nil {
		writeErr(w, r, "InvalidArgument", "could not read request body")
		return
	}
	o := metadata.Object{Bucket: bucket, Key: key, OwnerID: defaultOwner, ContentType: r.Header.Get("Content-Type")}
	if o.ContentType == "" {
		o.ContentType = "binary/octet-stream"
	}
	if int64(len(head)) <= small { // small: bytes go into SQLite (ADR 0013)
		sum := md5.Sum(head) //nolint:gosec
		o.Size, o.ETag, o.Payload = int64(len(head)), hex.EncodeToString(sum[:]), head
	} else { // large: stream to a file
		b, err := s.blobs.Write(io.MultiReader(bytes.NewReader(head), body))
		if err != nil {
			writeErr(w, r, "InternalError", "could not store object")
			return
		}
		o.Size, o.ETag, o.BlobID = b.Size, b.MD5, b.ID
	}
	old, err := s.meta.PutObject(o)
	if err != nil {
		if o.BlobID != "" {
			_ = s.blobs.Delete(o.BlobID) // best effort; leftovers are orphan-collected in Phase 4
		}
		s.fail(w, r, err)
		return
	}
	if old != "" {
		_ = s.blobs.Delete(old)
	}
	w.Header().Set("ETag", `"`+o.ETag+`"`)
	w.WriteHeader(http.StatusOK)
}

// getObject serves GET and HEAD. http.ServeContent supplies Range and If-* handling.
func (s *Server) getObject(w http.ResponseWriter, r *http.Request, bucket, key string) {
	o, err := s.meta.GetObject(bucket, key)
	if errors.Is(err, metadata.ErrNoSuchKey) { // report a missing bucket as such
		if _, berr := s.meta.GetBucket(bucket); berr != nil {
			err = berr
		}
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	var content io.ReadSeeker
	if o.BlobID == "" {
		content = bytes.NewReader(o.Payload)
	} else {
		f, err := s.blobs.Open(o.BlobID)
		if err != nil {
			writeErr(w, r, "InternalError", "object data is unavailable")
			return
		}
		defer func() { _ = f.Close() }()
		content = f
	}
	w.Header().Set("ETag", `"`+o.ETag+`"`)
	w.Header().Set("Content-Type", o.ContentType)
	http.ServeContent(w, r, "", o.CreatedAt, content)
}

func (s *Server) deleteObject(w http.ResponseWriter, r *http.Request, bucket, key string) {
	if _, err := s.meta.GetBucket(bucket); err != nil {
		s.fail(w, r, err)
		return
	}
	blob, err := s.meta.DeleteObject(bucket, key)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if blob != "" {
		_ = s.blobs.Delete(blob)
	}
	w.WriteHeader(http.StatusNoContent)
}

// listObjects serves ListObjects (v1) and ListObjectsV2.
func (s *Server) listObjects(w http.ResponseWriter, r *http.Request, bucket string) {
	q := r.URL.Query()
	v2 := q.Get("list-type") == "2"
	max := 1000
	if v := q.Get("max-keys"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			writeErr(w, r, "InvalidArgument", "max-keys must be a non-negative integer")
			return
		}
		max = min(n, max)
	}
	after, token := q.Get("marker"), q.Get("continuation-token")
	if v2 {
		after = q.Get("start-after")
		if token != "" {
			b, err := base64.RawURLEncoding.DecodeString(token)
			if err != nil {
				writeErr(w, r, "InvalidArgument", "invalid continuation token")
				return
			}
			after = string(b)
		}
	}
	res, err := s.meta.ListObjects(bucket, metadata.ListQuery{Prefix: q.Get("prefix"), Delimiter: q.Get("delimiter"), After: after, Max: max})
	if err != nil {
		s.fail(w, r, err)
		return
	}
	enc := func(v string) string { return v }
	out := listBucketResult{Xmlns: s3NS, Name: bucket, MaxKeys: max, IsTruncated: res.Truncated}
	if q.Get("encoding-type") == "url" { // clients such as aws-cli request this and decode the result
		enc = url.PathEscape
		out.EncodingType = "url"
	}
	out.Prefix, out.Delimiter = enc(q.Get("prefix")), enc(q.Get("delimiter"))
	for _, o := range res.Objects {
		out.Contents = append(out.Contents, contents{enc(o.Key), isoTime(o.CreatedAt), `"` + o.ETag + `"`, o.Size, "STANDARD"})
	}
	for _, p := range res.CommonPrefixes {
		out.CommonPrefixes = append(out.CommonPrefixes, commonPrefix{enc(p)})
	}
	if v2 {
		n := len(res.Objects) + len(res.CommonPrefixes)
		out.KeyCount, out.ContinuationToken, out.StartAfter = &n, token, enc(q.Get("start-after"))
		if res.Truncated {
			out.NextContinuationToken = base64.RawURLEncoding.EncodeToString([]byte(res.Last))
		}
	} else {
		m := enc(q.Get("marker"))
		out.Marker = &m
		if res.Truncated && out.Delimiter != "" {
			out.NextMarker = enc(res.Last)
		}
	}
	writeXML(w, http.StatusOK, out)
}

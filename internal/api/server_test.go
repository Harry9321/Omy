package api

import (
	"encoding/xml"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Harry9321/Omy/internal/config"
	"github.com/Harry9321/Omy/internal/metadata"
	"github.com/Harry9321/Omy/internal/storage"
)

// newTestServer runs the real handlers over a real SQLite store and blob dir in a temp dir.
func newTestServer(t *testing.T, smallMax int64) (*httptest.Server, string) {
	t.Helper()
	dir := t.TempDir()
	meta, err := metadata.Open(filepath.Join(dir, "meta.db"))
	if err != nil {
		t.Fatal(err)
	}
	blobs, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.SmallFileMax = smallMax
	ts := httptest.NewServer(New(meta, blobs, cfg))
	t.Cleanup(func() { ts.Close(); _ = meta.Close() })
	return ts, dir
}

func do(t *testing.T, method, url, body string, hdr ...string) (int, string, http.Header) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header
}

func want(t *testing.T, got, wantStatus int, body, wantBody string) {
	t.Helper()
	if got != wantStatus || (wantBody != "" && !strings.Contains(body, wantBody)) {
		t.Fatalf("status %d (want %d), body %q (want it to contain %q)", got, wantStatus, body, wantBody)
	}
}

func TestHealthz(t *testing.T) {
	ts, _ := newTestServer(t, 10)
	st, body, _ := do(t, "GET", ts.URL+"/healthz", "")
	want(t, st, 200, body, "ok")
}

func TestBucketsAndSmallObject(t *testing.T) {
	ts, _ := newTestServer(t, 1024)
	st, body, _ := do(t, "PUT", ts.URL+"/Bad_Name", "")
	want(t, st, 400, body, "InvalidBucketName")
	st, body, _ = do(t, "PUT", ts.URL+"/bkt", "")
	want(t, st, 200, body, "")
	st, body, _ = do(t, "PUT", ts.URL+"/bkt", "")
	want(t, st, 409, body, "BucketAlreadyOwnedByYou")
	st, body, h := do(t, "PUT", ts.URL+"/bkt/hello.txt", "hi", "Content-Type", "text/plain")
	want(t, st, 200, body, "")
	if h.Get("ETag") != `"49f68a5c8493ec2c0bf489821c21fc3b"` { // md5("hi")
		t.Fatalf("etag %q", h.Get("ETag"))
	}
	st, body, h = do(t, "GET", ts.URL+"/bkt/hello.txt", "")
	want(t, st, 200, body, "hi")
	if h.Get("Content-Type") != "text/plain" {
		t.Fatalf("content-type %q", h.Get("Content-Type"))
	}
	st, body, _ = do(t, "HEAD", ts.URL+"/bkt/hello.txt", "")
	want(t, st, 200, body, "")
	st, body, _ = do(t, "GET", ts.URL+"/bkt/missing", "")
	want(t, st, 404, body, "NoSuchKey")
	st, body, _ = do(t, "GET", ts.URL+"/nobucket/x", "")
	want(t, st, 404, body, "NoSuchBucket")
	st, body, _ = do(t, "DELETE", ts.URL+"/bkt", "")
	want(t, st, 409, body, "BucketNotEmpty")
	st, body, _ = do(t, "DELETE", ts.URL+"/bkt/hello.txt", "")
	want(t, st, 204, body, "")
	st, body, _ = do(t, "DELETE", ts.URL+"/bkt", "")
	want(t, st, 204, body, "")
	st, body, _ = do(t, "POST", ts.URL+"/bkt?delete", "")
	want(t, st, 501, body, "NotImplemented")
}

func blobCount(t *testing.T, dir string) (n int) {
	t.Helper()
	_ = filepath.WalkDir(filepath.Join(dir, "blobs"), func(_ string, d fs.DirEntry, _ error) error {
		if d != nil && !d.IsDir() {
			n++
		}
		return nil
	})
	return n
}

func TestLargeObjectRangeAndOverwrite(t *testing.T) {
	ts, dir := newTestServer(t, 4)
	do(t, "PUT", ts.URL+"/bkt", "")
	st, body, _ := do(t, "PUT", ts.URL+"/bkt/big", "0123456789")
	want(t, st, 200, body, "")
	if blobCount(t, dir) != 1 {
		t.Fatal("large object should be one blob file")
	}
	st, body, _ = do(t, "GET", ts.URL+"/bkt/big", "", "Range", "bytes=2-4")
	want(t, st, 206, body, "234")
	// overwriting with a small object deletes the old blob
	do(t, "PUT", ts.URL+"/bkt/big", "x")
	if blobCount(t, dir) != 0 {
		t.Fatal("old blob should be deleted after overwrite")
	}
	st, body, _ = do(t, "GET", ts.URL+"/bkt/big", "")
	want(t, st, 200, body, "x")
	// deleting a large object deletes its blob
	do(t, "PUT", ts.URL+"/bkt/big2", "0123456789")
	do(t, "DELETE", ts.URL+"/bkt/big2", "")
	if blobCount(t, dir) != 0 {
		t.Fatal("blob should be deleted with the object")
	}
}

func TestAWSChunkedBody(t *testing.T) {
	ts, _ := newTestServer(t, 1024)
	do(t, "PUT", ts.URL+"/bkt", "")
	st, body, _ := do(t, "PUT", ts.URL+"/bkt/c", "5;chunk-signature=abc\r\nhello\r\n0\r\n\r\n", "x-amz-content-sha256", "STREAMING-AWS4-HMAC-SHA256-PAYLOAD")
	want(t, st, 200, body, "")
	st, body, _ = do(t, "GET", ts.URL+"/bkt/c", "")
	want(t, st, 200, body, "hello")
}

func listKeys(t *testing.T, res listBucketResult) (keys, prefixes []string) {
	t.Helper()
	for _, c := range res.Contents {
		keys = append(keys, c.Key)
	}
	for _, p := range res.CommonPrefixes {
		prefixes = append(prefixes, p.Prefix)
	}
	return
}

func list(t *testing.T, url string) listBucketResult {
	t.Helper()
	st, body, _ := do(t, "GET", url, "")
	want(t, st, 200, body, "")
	var res listBucketResult
	if err := xml.Unmarshal([]byte(body), &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func TestListing(t *testing.T) {
	ts, _ := newTestServer(t, 1024)
	do(t, "PUT", ts.URL+"/bkt", "")
	for _, k := range []string{"a/1", "a/2", "b", "c/x", "c/y/z"} {
		do(t, "PUT", ts.URL+"/bkt/"+k, "v")
	}
	keys, prefixes := listKeys(t, list(t, ts.URL+"/bkt?list-type=2&delimiter=/"))
	if strings.Join(keys, ",") != "b" || strings.Join(prefixes, ",") != "a/,c/" {
		t.Fatalf("delimiter listing: keys=%v prefixes=%v", keys, prefixes)
	}
	keys, prefixes = listKeys(t, list(t, ts.URL+"/bkt?list-type=2&prefix=c/&delimiter=/"))
	if strings.Join(keys, ",") != "c/x" || strings.Join(prefixes, ",") != "c/y/" {
		t.Fatalf("prefix listing: keys=%v prefixes=%v", keys, prefixes)
	}
	// page through everything one entry at a time, with a delimiter (v2 tokens) and without (v1 marker)
	var all []string
	url := ts.URL + "/bkt?list-type=2&max-keys=1&delimiter=/"
	for range 10 {
		res := list(t, url)
		k, p := listKeys(t, res)
		all = append(append(all, k...), p...)
		if !res.IsTruncated {
			break
		}
		url = ts.URL + "/bkt?list-type=2&max-keys=1&delimiter=/&continuation-token=" + res.NextContinuationToken
	}
	if strings.Join(all, ",") != "a/,b,c/" {
		t.Fatalf("paged v2: %v", all)
	}
	all, marker := nil, ""
	for range 10 {
		res := list(t, ts.URL+"/bkt?max-keys=2&marker="+marker)
		k, _ := listKeys(t, res)
		all = append(all, k...)
		if !res.IsTruncated {
			break
		}
		marker = k[len(k)-1]
	}
	if strings.Join(all, ",") != "a/1,a/2,b,c/x,c/y/z" {
		t.Fatalf("paged v1: %v", all)
	}
	st, body, _ := do(t, "GET", ts.URL+"/nobucket?list-type=2", "")
	want(t, st, 404, body, "NoSuchBucket")
}

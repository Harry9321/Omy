package metadata

import (
	"database/sql"
	"errors"
	"strings"
	"time"
)

var ErrNoSuchKey = errors.New("no such key")

// Object is one stored object's record. Small objects carry Payload; large ones carry BlobID.
type Object struct {
	Bucket, Key, OwnerID string
	Size                 int64
	ETag, ContentType    string
	CreatedAt            time.Time
	Payload              []byte
	BlobID               string
}

// PutObject stores or overwrites an object and returns the blob ID the overwrite
// replaced (empty if none) so the caller can delete that file.
func (s *Store) PutObject(o Object) (oldBlobID string, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }() // no-op after Commit
	var n int
	if err := tx.QueryRow(`SELECT count(*) FROM buckets WHERE name=?`, o.Bucket).Scan(&n); err != nil {
		return "", err
	}
	if n == 0 {
		return "", ErrNoSuchBucket
	}
	var old sql.NullString
	err = tx.QueryRow(`SELECT blob_id FROM objects WHERE bucket=? AND key=?`, o.Bucket, o.Key).Scan(&old)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	_, err = tx.Exec(`INSERT INTO objects(bucket,key,owner_id,size,etag,content_type,created_at,payload,blob_id)
		VALUES(?,?,?,?,?,?,?,?,?)
		ON CONFLICT(bucket,key) DO UPDATE SET owner_id=excluded.owner_id, size=excluded.size, etag=excluded.etag,
		content_type=excluded.content_type, created_at=excluded.created_at, payload=excluded.payload, blob_id=excluded.blob_id`,
		o.Bucket, o.Key, o.OwnerID, o.Size, o.ETag, o.ContentType, time.Now().UTC().Format(time.RFC3339Nano),
		o.Payload, sql.NullString{String: o.BlobID, Valid: o.BlobID != ""})
	if err != nil {
		return "", err
	}
	return old.String, tx.Commit()
}

func (s *Store) GetObject(bucket, key string) (Object, error) {
	o := Object{Bucket: bucket, Key: key}
	var blob sql.NullString
	var ts string
	err := s.db.QueryRow(`SELECT owner_id,size,etag,content_type,created_at,payload,blob_id FROM objects WHERE bucket=? AND key=?`,
		bucket, key).Scan(&o.OwnerID, &o.Size, &o.ETag, &o.ContentType, &ts, &o.Payload, &blob)
	if errors.Is(err, sql.ErrNoRows) {
		return o, ErrNoSuchKey
	}
	if err != nil {
		return o, err
	}
	o.BlobID = blob.String
	o.CreatedAt, err = time.Parse(time.RFC3339Nano, ts)
	return o, err
}

// DeleteObject removes an object (deleting a missing one is not an error, as in S3)
// and returns its blob ID, if any, so the caller can delete the file.
func (s *Store) DeleteObject(bucket, key string) (blobID string, err error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	var blob sql.NullString
	err = tx.QueryRow(`SELECT blob_id FROM objects WHERE bucket=? AND key=?`, bucket, key).Scan(&blob)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	if _, err := tx.Exec(`DELETE FROM objects WHERE bucket=? AND key=?`, bucket, key); err != nil {
		return "", err
	}
	return blob.String, tx.Commit()
}

type ListQuery struct {
	Prefix, Delimiter string
	After             string // return only keys/prefixes sorted after this
	Max               int
}

type ListResult struct {
	Objects        []Object // Payload is not loaded
	CommonPrefixes []string
	Truncated      bool
	Last           string // last returned key or prefix; the next page's After
}

// ListObjects lists keys in UTF-8 byte order, rolling keys up into common prefixes at the delimiter.
// shortcut: keys under an already-returned common prefix are scanned and skipped, not jumped over; add a seek if huge prefixes get slow.
func (s *Store) ListObjects(bucket string, q ListQuery) (ListResult, error) {
	var res ListResult
	if _, err := s.GetBucket(bucket); err != nil {
		return res, err
	}
	if q.Max <= 0 {
		return res, nil
	}
	rows, err := s.db.Query(`SELECT key,size,etag,created_at FROM objects WHERE bucket=? AND key>=? AND key>? ORDER BY key`,
		bucket, q.Prefix, q.After)
	if err != nil {
		return res, err
	}
	defer func() { _ = rows.Close() }()
	// After ending in the delimiter (and longer than the prefix) is a common prefix returned on the previous page.
	skipUnder := ""
	if q.Delimiter != "" && len(q.After) > len(q.Prefix) && strings.HasSuffix(q.After, q.Delimiter) {
		skipUnder = q.After
	}
	var lastCP string
	for rows.Next() {
		o := Object{Bucket: bucket}
		var ts string
		if err := rows.Scan(&o.Key, &o.Size, &o.ETag, &ts); err != nil {
			return res, err
		}
		if !strings.HasPrefix(o.Key, q.Prefix) {
			break // sorted, so nothing later matches either
		}
		if skipUnder != "" && strings.HasPrefix(o.Key, skipUnder) {
			continue
		}
		cp := ""
		if q.Delimiter != "" {
			rest := o.Key[len(q.Prefix):]
			if i := strings.Index(rest, q.Delimiter); i >= 0 {
				cp = q.Prefix + rest[:i+len(q.Delimiter)]
				if cp == lastCP {
					continue
				}
			}
		}
		if len(res.Objects)+len(res.CommonPrefixes) == q.Max {
			res.Truncated = true
			break
		}
		if cp != "" {
			lastCP = cp
			res.CommonPrefixes = append(res.CommonPrefixes, cp)
			res.Last = cp
			continue
		}
		if o.CreatedAt, err = time.Parse(time.RFC3339Nano, ts); err != nil {
			return res, err
		}
		res.Objects = append(res.Objects, o)
		res.Last = o.Key
	}
	return res, rows.Err()
}

package api

import (
	"encoding/xml"
	"net/http"
)

const s3NS = "http://s3.amazonaws.com/doc/2006-03-01/"

// errStatus maps S3 error codes to HTTP statuses.
var errStatus = map[string]int{
	"NoSuchBucket": 404, "NoSuchKey": 404,
	"BucketNotEmpty": 409, "BucketAlreadyOwnedByYou": 409, "BucketAlreadyExists": 409,
	"InvalidBucketName": 400, "InvalidArgument": 400, "KeyTooLongError": 400,
	"MethodNotAllowed": 405, "NotImplemented": 501, "InternalError": 500,
}

type errorBody struct {
	XMLName  xml.Name `xml:"Error"`
	Code     string
	Message  string
	Resource string
}

func writeXML(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, r *http.Request, code, msg string) {
	status := errStatus[code]
	if status == 0 {
		status = http.StatusInternalServerError
	}
	if r.Method == http.MethodHead { // HEAD responses have no body
		w.WriteHeader(status)
		return
	}
	writeXML(w, status, errorBody{Code: code, Message: msg, Resource: r.URL.Path})
}

type owner struct {
	ID          string
	DisplayName string
}

type listAllMyBuckets struct {
	XMLName xml.Name `xml:"ListAllMyBucketsResult"`
	Xmlns   string   `xml:"xmlns,attr"`
	Owner   owner
	Buckets []bucketEntry `xml:"Buckets>Bucket"`
}

type bucketEntry struct {
	Name         string
	CreationDate string
}

type locationConstraint struct {
	XMLName xml.Name `xml:"LocationConstraint"`
	Xmlns   string   `xml:"xmlns,attr"`
	Value   string   `xml:",chardata"`
}

type contents struct {
	Key          string
	LastModified string
	ETag         string
	Size         int64
	StorageClass string
}

type commonPrefix struct{ Prefix string }

// listBucketResult serves both ListObjects (v1) and ListObjectsV2; fields of the other version stay nil/empty.
type listBucketResult struct {
	XMLName               xml.Name `xml:"ListBucketResult"`
	Xmlns                 string   `xml:"xmlns,attr"`
	Name                  string
	Prefix                string
	Delimiter             string `xml:",omitempty"`
	MaxKeys               int
	EncodingType          string `xml:",omitempty"`
	IsTruncated           bool
	Marker                *string `xml:",omitempty"` // v1
	NextMarker            string  `xml:",omitempty"` // v1
	KeyCount              *int    `xml:",omitempty"` // v2
	ContinuationToken     string  `xml:",omitempty"` // v2
	NextContinuationToken string  `xml:",omitempty"` // v2
	StartAfter            string  `xml:",omitempty"` // v2
	Contents              []contents
	CommonPrefixes        []commonPrefix
}

package model

type Image struct {
	ContentType string
	Data        []byte
	ETag        string
	Size        int64
}

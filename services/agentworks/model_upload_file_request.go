package agentworks

import "io"

type UploadFileRequest struct {
	File     io.ReadCloser `json:"-"`
	FileName *string       `json:"-"`
}

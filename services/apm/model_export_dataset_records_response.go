package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

import "io"

type ExportDatasetRecordsResponse struct {
	bce.BaseResponse
	ObjectContent io.ReadCloser `json:"-"`
}

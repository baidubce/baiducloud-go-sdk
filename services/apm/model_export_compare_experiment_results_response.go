package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

import "io"

type ExportCompareExperimentResultsResponse struct {
	bce.BaseResponse
	ObjectContent io.ReadCloser `json:"-"`
}

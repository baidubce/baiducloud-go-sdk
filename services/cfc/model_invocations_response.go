package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

import "io"

type InvocationsResponse struct {
	bce.BaseResponse
	ObjectContent io.ReadCloser `json:"-"`
}

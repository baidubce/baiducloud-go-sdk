package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type SignResponse struct {
	bce.BaseResponse
	KeyId      *string `json:"keyId,omitempty"`
	KeyVersion *string `json:"keyVersion,omitempty"`
	Signature  *string `json:"signature,omitempty"`
}

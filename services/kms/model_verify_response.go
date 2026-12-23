package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type VerifyResponse struct {
	bce.BaseResponse
	KeyId          *string `json:"keyId,omitempty"`
	KeyVersion     *string `json:"keyVersion,omitempty"`
	SignatureValid *bool   `json:"signatureValid,omitempty"`
}

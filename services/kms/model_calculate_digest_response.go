package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CalculateDigestResponse struct {
	bce.BaseResponse
	KeyId         *string `json:"keyId,omitempty"`
	HashContextIn *string `json:"hashContextIn,omitempty"`
	Digest        *string `json:"digest,omitempty"`
}

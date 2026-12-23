package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DecryptResponse struct {
	bce.BaseResponse
	KeyId     *string `json:"keyId,omitempty"`
	Plaintext *string `json:"plaintext,omitempty"`
}

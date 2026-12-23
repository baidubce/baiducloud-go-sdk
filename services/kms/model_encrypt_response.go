package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type EncryptResponse struct {
	bce.BaseResponse
	KeyId      *string `json:"keyId,omitempty"`
	Ciphertext *string `json:"ciphertext,omitempty"`
}

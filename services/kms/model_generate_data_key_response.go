package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GenerateDataKeyResponse struct {
	bce.BaseResponse
	KeyId      *string `json:"keyId,omitempty"`
	Plaintext  *string `json:"plaintext,omitempty"`
	Ciphertext *string `json:"ciphertext,omitempty"`
}

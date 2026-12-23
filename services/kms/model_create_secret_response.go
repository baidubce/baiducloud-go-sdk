package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateSecretResponse struct {
	bce.BaseResponse
	Success  *bool   `json:"Success,omitempty"`
	SecretId *string `json:"SecretId,omitempty"`
}

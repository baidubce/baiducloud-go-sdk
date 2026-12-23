package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type PutSecretValueResponse struct {
	bce.BaseResponse
	SecretId *string `json:"SecretId,omitempty"`
	Success  *bool   `json:"Success,omitempty"`
}

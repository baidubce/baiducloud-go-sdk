package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateKeyResponse struct {
	bce.BaseResponse
	KeyMetadata *KeyMetadata `json:"keyMetadata,omitempty"`
}

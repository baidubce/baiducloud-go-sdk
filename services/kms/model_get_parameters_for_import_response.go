package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetParametersForImportResponse struct {
	bce.BaseResponse
	KeyId          *string `json:"keyId,omitempty"`
	ImportToken    *string `json:"importToken,omitempty"`
	TokenValidTill *string `json:"tokenValidTill,omitempty"`
	PublicKey      *string `json:"publicKey,omitempty"`
}

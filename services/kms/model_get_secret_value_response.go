package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetSecretValueResponse struct {
	bce.BaseResponse
	SecretId          *string           `json:"SecretId,omitempty"`
	SecretVersion     *string           `json:"SecretVersion,omitempty"`
	SecretGenericData *string           `json:"SecretGenericData,omitempty"`
	SecretRdsData     []*SecretRdsModel `json:"SecretRdsData,omitempty"`
	SecretBccData     SecretBccList     `json:"SecretBccData,omitempty"`
	RotateAccount     *string           `json:"RotateAccount,omitempty"`
}

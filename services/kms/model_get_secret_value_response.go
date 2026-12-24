package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetSecretValueResponse struct {
	bce.BaseResponse
	SecretId                 *string           `json:"SecretId,omitempty"`
	SecretVersion            *string           `json:"SecretVersion,omitempty"`
	SecretGenericData        *string           `json:"SecretGenericData,omitempty"`
	SecretRdsData            []*SecretRdsModel `json:"SecretRdsData,omitempty"`
	SecretRdsDataAccount     *string           `json:"SecretRdsData[].Account,omitempty"`
	SecretRdsDataPassword    *string           `json:"SecretRdsData[].Password,omitempty"`
	SecretBccData            []*SecretBccModel `json:"SecretBccData,omitempty"`
	SecretBccDataUserName    *string           `json:"SecretBccData[].UserName,omitempty"`
	SecretBccDataPassword    *string           `json:"SecretBccData[].Password,omitempty"`
	SecretBccDataPrivateKey  *string           `json:"SecretBccData[].PrivateKey,omitempty"`
	SecretBccDataPublicKey   *string           `json:"SecretBccData[].PublicKey,omitempty"`
	SecretBccDataFingerPrint *string           `json:"SecretBccData[].FingerPrint,omitempty"`
	RotateAccount            *string           `json:"RotateAccount,omitempty"`
}

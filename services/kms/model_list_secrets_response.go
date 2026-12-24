package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListSecretsResponse struct {
	bce.BaseResponse
	PageNumber                    *int32         `json:"pageNumber,omitempty"`
	PageSize                      *int32         `json:"pageSize,omitempty"`
	TotalCount                    *int32         `json:"totalCount,omitempty"`
	SecretsList                   []*interface{} `json:"secretsList,omitempty"`
	SecretsListSecretId           *string        `json:"secretsList[].SecretId,omitempty"`
	SecretsListSecretName         *string        `json:"secretsList[].SecretName,omitempty"`
	SecretsListSecretVersion      *string        `json:"secretsList[].SecretVersion,omitempty"`
	SecretsListSecretType         *string        `json:"secretsList[].SecretType,omitempty"`
	SecretsListSecretStatus       *string        `json:"secretsList[].SecretStatus,omitempty"`
	SecretsListScheduleDeleteTime *string        `json:"secretsList[].ScheduleDeleteTime,omitempty"`
	SecretsListUpdateTime         *string        `json:"secretsList[].UpdateTime,omitempty"`
	SecretsListNextRotateTime     *string        `json:"secretsList[].NextRotateTime,omitempty"`
	SecretsListRotateEnabled      *bool          `json:"secretsList[].RotateEnabled,omitempty"`
	SecretsListRotateInterval     *int32         `json:"secretsList[].RotateInterval,omitempty"`
}

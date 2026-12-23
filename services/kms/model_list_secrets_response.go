package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListSecretsResponse struct {
	bce.BaseResponse
	PageNumber  *int32           `json:"pageNumber,omitempty"`
	PageSize    *int32           `json:"pageSize,omitempty"`
	TotalCount  *int32           `json:"totalCount,omitempty"`
	SecretsList []*SecretSummary `json:"secretsList,omitempty"`
}

type SecretSummary struct {
	SecretId           *string `json:"SecretId,omitempty"`
	SecretName         *string `json:"SecretName,omitempty"`
	SecretVersion      *string `json:"SecretVersion,omitempty"`
	SecretType         *string `json:"SecretType,omitempty"`
	SecretStatus       *string `json:"SecretStatus,omitempty"`
	ScheduleDeleteTime *string `json:"ScheduleDeleteTime,omitempty"`
	UpdateTime         *string `json:"UpdateTime,omitempty"`
	NextRotateTime     *string `json:"NextRotateTime,omitempty"`
	RotateEnabled      *bool   `json:"RotateEnabled,omitempty"`
	RotateInterval     *int32  `json:"RotateInterval,omitempty"`
}

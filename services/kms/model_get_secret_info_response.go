package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetSecretInfoResponse struct {
	bce.BaseResponse
	SecretId          *string              `json:"SecretId,omitempty"`
	SecretName        *string              `json:"SecretName,omitempty"`
	SecretType        *string              `json:"SecretType,omitempty"`
	SecretStatus      *string              `json:"SecretStatus,omitempty"`
	KmsKeyId          *string              `json:"KmsKeyId,omitempty"`
	Description       *string              `json:"Description,omitempty"`
	CreateTime        *string              `json:"CreateTime,omitempty"`
	UpdateTime        *string              `json:"UpdateTime,omitempty"`
	PrevRotateTime    *string              `json:"PrevRotateTime,omitempty"`
	BccInstanceId     *string              `json:"BccInstanceId,omitempty"`
	RdsInstanceId     *string              `json:"RdsInstanceId,omitempty"`
	AccountMode       *int32               `json:"AccountMode,omitempty"`
	GenericSecretList []*GenericSecretInfo `json:"GenericSecretList,omitempty"`
	BccSecretList     []*string            `json:"BccSecretList,omitempty"`
	RdsSecretList     []*string            `json:"RdsSecretList,omitempty"`
	RotateEnabled     *bool                `json:"RotateEnabled,omitempty"`
	RotateInterval    *int32               `json:"RotateInterval,omitempty"`
}

type GenericSecretInfo struct {
	Version    *string `json:"version,omitempty"`
	Status     *string `json:"status,omitempty"`
	CreateTime *string `json:"createTime,omitempty"`
}

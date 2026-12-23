package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ScheduleKeyDeletionResponse struct {
	bce.BaseResponse
	KeyId        *string `json:"keyId,omitempty"`
	DeletionDate *string `json:"deletionDate,omitempty"`
}

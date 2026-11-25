package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type VersionUpgradeMigrationEvaluationApiResponse struct {
	bce.BaseResponse
	Pass   *bool   `json:"pass,omitempty"`
	ErrMsg *string `json:"errMsg,omitempty"`
}

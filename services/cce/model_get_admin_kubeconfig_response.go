package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetAdminKubeconfigResponse struct {
	bce.BaseResponse
	KubeConfig     *string `json:"kubeConfig,omitempty"`
	KubeConfigType *string `json:"kubeConfigType,omitempty"`
	RequestID      *string `json:"requestID,omitempty"`
}

package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type PublishVersionResponse struct {
	bce.BaseResponse
	Uid          *string            `json:"Uid,omitempty"`
	Description  *string            `json:"Description,omitempty"`
	FunctionBrn  *string            `json:"FunctionBrn,omitempty"`
	Region       *string            `json:"Region,omitempty"`
	Timeout      *int32             `json:"Timeout,omitempty"`
	VersionDesc  *string            `json:"VersionDesc,omitempty"`
	UpdatedAt    *string            `json:"UpdatedAt,omitempty"`
	LastModified *string            `json:"LastModified,omitempty"`
	CodeSha256   *string            `json:"CodeSha256,omitempty"`
	CodeSize     *int32             `json:"CodeSize,omitempty"`
	FunctionArn  *string            `json:"FunctionArn,omitempty"`
	FunctionName *string            `json:"FunctionName,omitempty"`
	Handler      *string            `json:"Handler,omitempty"`
	Version      *string            `json:"Version,omitempty"`
	Runtime      *string            `json:"Runtime,omitempty"`
	MemorySize   *int32             `json:"MemorySize,omitempty"`
	Environment  *map[string]string `json:"Environment,omitempty"`
	CommitId     *string            `json:"CommitId,omitempty"`
	Role         *string            `json:"Role,omitempty"`
	LogType      *string            `json:"LogType,omitempty"`
	LogBosDir    *string            `json:"LogBosDir,omitempty"`
}

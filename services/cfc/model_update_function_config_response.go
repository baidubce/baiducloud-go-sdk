package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateFunctionConfigResponse struct {
	bce.BaseResponse
	Uid                *string      `json:"Uid,omitempty"`
	FunctionName       *string      `json:"FunctionName,omitempty"`
	FunctionBrn        *string      `json:"FunctionBrn,omitempty"`
	FunctionArn        *string      `json:"FunctionArn,omitempty"`
	Description        *string      `json:"Description,omitempty"`
	Region             *string      `json:"Region,omitempty"`
	Version            *string      `json:"Version,omitempty"`
	VersionDesc        *string      `json:"VersionDesc,omitempty"`
	Runtime            *string      `json:"Runtime,omitempty"`
	Handler            *string      `json:"Handler,omitempty"`
	MemorySize         *int32       `json:"MemorySize,omitempty"`
	Timeout            *int32       `json:"Timeout,omitempty"`
	Environment        *Environment `json:"Environment,omitempty"`
	CodeSha256         *string      `json:"CodeSha256,omitempty"`
	CodeSize           *int32       `json:"CodeSize,omitempty"`
	CommitId           *string      `json:"CommitId,omitempty"`
	UpdatedAt          *string      `json:"UpdatedAt,omitempty"`
	LastModified       *string      `json:"LastModified,omitempty"`
	Role               *string      `json:"Role,omitempty"`
	LogType            *string      `json:"LogType,omitempty"`
	LogBosDir          *string      `json:"LogBosDir,omitempty"`
	BlsLogSet          *string      `json:"BlsLogSet,omitempty"`
	DeadLetterTopic    *string      `json:"DeadLetterTopic,omitempty"`
	VpcConfig          *VpcConfig   `json:"VpcConfig,omitempty"`
	PodConcurrentQuota *int32       `json:"PodConcurrentQuota,omitempty"`
	ServiceName        *string      `json:"ServiceName,omitempty"`
	WorkspaceID        *string      `json:"WorkspaceID,omitempty"`
}

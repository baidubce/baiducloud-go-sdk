package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetEventSourceMappingResponse struct {
	bce.BaseResponse
	UUID                  *string `json:"UUID,omitempty"`
	BatchSize             *int32  `json:"BatchSize,omitempty"`
	FunctionBrn           *string `json:"FunctionBrn,omitempty"`
	FunctionArn           *string `json:"FunctionArn,omitempty"`
	EventSourceBrn        *string `json:"EventSourceBrn,omitempty"`
	EventSourceArn        *string `json:"EventSourceArn,omitempty"`
	CfcType               *string `json:"Type,omitempty"`
	FunctionName          *string `json:"FunctionName,omitempty"`
	StartingPosition      *string `json:"StartingPosition,omitempty"`
	State                 *string `json:"State,omitempty"`
	StateTransitionReason *string `json:"StateTransitionReason,omitempty"`
	LastProcessingResult  *string `json:"LastProcessingResult,omitempty"`
	LastModified          *string `json:"LastModified,omitempty"`
	WorkspaceID           *string `json:"WorkspaceID,omitempty"`
	ClusterID             *string `json:"clusterID,omitempty"`
	ConsumerGroupId       *string `json:"ConsumerGroupId,omitempty"`
	MetaHostEndpoint      *string `json:"MetaHostEndpoint,omitempty"`
	MetaHostPort          *int32  `json:"MetaHostPort,omitempty"`
	ClusterName           *string `json:"ClusterName,omitempty"`
	PipeName              *string `json:"PipeName,omitempty"`
	PipeletNum            *int32  `json:"PipeletNum,omitempty"`
	StartPoint            *int64  `json:"StartPoint,omitempty"`
	ACLName               *string `json:"ACLName,omitempty"`
	AuthMode              *string `json:"AuthMode,omitempty"`
}

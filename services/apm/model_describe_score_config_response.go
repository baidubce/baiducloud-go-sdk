package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeScoreConfigResponse struct {
	bce.BaseResponse
	Success          *bool     `json:"success,omitempty"`
	Code             *string   `json:"code,omitempty"`
	Message          *string   `json:"message,omitempty"`
	RequestId        *string   `json:"requestId,omitempty"`
	ScoreConfigId    *string   `json:"scoreConfigId,omitempty"`
	Name             *string   `json:"name,omitempty"`
	Source           *string   `json:"source,omitempty"`
	State            *string   `json:"state,omitempty"`
	DataType         *string   `json:"dataType,omitempty"`
	UpdatedTimestamp *string   `json:"updatedTimestamp,omitempty"`
	Description      *string   `json:"description,omitempty"`
	Rule             *string   `json:"rule,omitempty"`
	EnumValues       []*string `json:"enumValues,omitempty"`
	MultiSelect      *bool     `json:"multiSelect,omitempty"`
	Min              *float64  `json:"min,omitempty"`
	Max              *float64  `json:"max,omitempty"`
}

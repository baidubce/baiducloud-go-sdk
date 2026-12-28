package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluatorResponse struct {
	bce.BaseResponse
	Success          *bool          `json:"success,omitempty"`
	Code             *string        `json:"code,omitempty"`
	Message          *string        `json:"message,omitempty"`
	RequestId        *string        `json:"requestId,omitempty"`
	Id               *string        `json:"id,omitempty"`
	Name             *string        `json:"name,omitempty"`
	Description      *string        `json:"description,omitempty"`
	CreatedTimestamp *string        `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string        `json:"updatedTimestamp,omitempty"`
	Source           *string        `json:"source,omitempty"`
	Tags             []*string      `json:"tags,omitempty"`
	Method           *string        `json:"method,omitempty"`
	Granules         []*string      `json:"granules,omitempty"`
	Judgement        *EvalJudgement `json:"judgement,omitempty"`
}

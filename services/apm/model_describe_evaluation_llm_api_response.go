package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluationLLMApiResponse struct {
	bce.BaseResponse
	Success                 *bool    `json:"success,omitempty"`
	Code                    *string  `json:"code,omitempty"`
	Message                 *string  `json:"message,omitempty"`
	RequestId               *string  `json:"requestId,omitempty"`
	Id                      *string  `json:"id,omitempty"`
	Name                    *string  `json:"name,omitempty"`
	Description             *string  `json:"description,omitempty"`
	CreatedTimestamp        *string  `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp        *string  `json:"updatedTimestamp,omitempty"`
	Source                  *string  `json:"source,omitempty"`
	Protocol                *string  `json:"protocol,omitempty"`
	Endpoint                *string  `json:"endpoint,omitempty"`
	ApiKey                  *string  `json:"apiKey,omitempty"`
	ModelName               *string  `json:"modelName,omitempty"`
	TimeoutSeconds          *float64 `json:"timeoutSeconds,omitempty"`
	MaxPromptTokenCount     *int32   `json:"maxPromptTokenCount,omitempty"`
	MaxCompletionTokenCount *int32   `json:"maxCompletionTokenCount,omitempty"`
}

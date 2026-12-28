package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeTrajectoryResponse struct {
	bce.BaseResponse
	Success          *bool                   `json:"success,omitempty"`
	Code             *string                 `json:"code,omitempty"`
	Message          *string                 `json:"message,omitempty"`
	RequestId        *string                 `json:"requestId,omitempty"`
	TraceId          *string                 `json:"traceId,omitempty"`
	SessionId        *string                 `json:"sessionId,omitempty"`
	StartTime        *string                 `json:"startTime,omitempty"`
	EndTime          *string                 `json:"endTime,omitempty"`
	EntryServiceName *string                 `json:"entryServiceName,omitempty"`
	UserId           *string                 `json:"userId,omitempty"`
	Duration         *int64                  `json:"duration,omitempty"`
	StepCount        *int64                  `json:"stepCount,omitempty"`
	InputTokens      *int64                  `json:"inputTokens,omitempty"`
	OutputTokens     *int64                  `json:"outputTokens,omitempty"`
	TotalTokens      *int64                  `json:"totalTokens,omitempty"`
	ErrorCount       *int64                  `json:"errorCount,omitempty"`
	SpanCount        *int64                  `json:"spanCount,omitempty"`
	LlmCallCount     *int64                  `json:"llmCallCount,omitempty"`
	ServiceNames     []*string               `json:"serviceNames,omitempty"`
	Models           []*string               `json:"models,omitempty"`
	Tools            []*string               `json:"tools,omitempty"`
	ToolCallCount    *int64                  `json:"toolCallCount,omitempty"`
	Input            *string                 `json:"input,omitempty"`
	Output           *string                 `json:"output,omitempty"`
	Trajectory       *map[string]interface{} `json:"trajectory,omitempty"`
}

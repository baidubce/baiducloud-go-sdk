package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryASingleChatRecordResponse struct {
	bce.BaseResponse
	MessageId    *string `json:"messageId,omitempty"`
	TurnId       *string `json:"turnId,omitempty"`
	Kind         *string `json:"kind,omitempty"`
	Content      *string `json:"content,omitempty"`
	ToolName     *string `json:"toolName,omitempty"`
	ToolCallId   *string `json:"toolCallId,omitempty"`
	ToolInput    *string `json:"toolInput,omitempty"`
	Status       *string `json:"status,omitempty"`
	ContentBytes *int64  `json:"contentBytes,omitempty"`
	Usage        *Usage  `json:"usage,omitempty"`
	OccurredAt   *string `json:"occurredAt,omitempty"`
}

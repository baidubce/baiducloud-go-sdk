package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type SubscribeSessionEventsResponse struct {
	bce.BaseResponse
	Id                           *string        `json:"id,omitempty"`
	Object                       *string        `json:"object,omitempty"`
	Created                      *int64         `json:"created,omitempty"`
	Model                        *string        `json:"model,omitempty"`
	Choices                      []*interface{} `json:"choices,omitempty"`
	ChoicesIndex                 *int32         `json:"choices[].index,omitempty"`
	ChoicesDelta                 *interface{}   `json:"choices[].delta,omitempty"`
	ChoicesDeltaRole             *string        `json:"choices[].delta.role,omitempty"`
	ChoicesDeltaReasoningContent *string        `json:"choices[].delta.reasoning_content,omitempty"`
	ChoicesDeltaContent          *string        `json:"choices[].delta.content,omitempty"`
	ChoicesFinishReason          *string        `json:"choices[].finish_reason,omitempty"`
	Usage                        *Usage         `json:"usage,omitempty"`
}

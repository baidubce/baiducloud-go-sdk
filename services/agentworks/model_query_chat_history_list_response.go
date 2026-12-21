package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryChatHistoryListResponse struct {
	bce.BaseResponse
	HistoryStatus *string        `json:"historyStatus,omitempty"`
	List          []*MessageResp `json:"list,omitempty"`
	IsTruncated   *bool          `json:"isTruncated,omitempty"`
	NextMarker    *string        `json:"nextMarker,omitempty"`
}

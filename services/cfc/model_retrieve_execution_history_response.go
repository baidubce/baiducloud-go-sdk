package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type RetrieveExecutionHistoryResponse struct {
	bce.BaseResponse
	Events            []*map[string]string `json:"events,omitempty"`
	EventsCostTime    *int64               `json:"events[].costTime,omitempty"`
	EventsEventDetail *string              `json:"events[].eventDetail,omitempty"`
	EventsEventId     *string              `json:"events[].eventId,omitempty"`
	EventsExecutionId *string              `json:"events[].executionId,omitempty"`
	EventsStateName   *string              `json:"events[].stateName,omitempty"`
	EventsTime        *int64               `json:"events[].time,omitempty"`
	EventsType        *string              `json:"events[].type,omitempty"`
}

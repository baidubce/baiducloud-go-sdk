package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetReportByTaskIDResponse struct {
	bce.BaseResponse
	TaskId               *string                                   `json:"taskId,omitempty"`
	InspectionItemsCount *int32                                    `json:"inspectionItemsCount,omitempty"`
	ReportItems          *map[string]map[string]InspectionItemInfo `json:"reportItems,omitempty"`
	InspectStartTime     *string                                   `json:"inspectStartTime,omitempty"`
	ReportDeliveryStatus *interface{}                              `json:"reportDeliveryStatus,omitempty"`
}

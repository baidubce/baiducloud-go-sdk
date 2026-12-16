package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryParameterTemplateApplicationRecordsResponse struct {
	bce.BaseResponse
	Records             *Array  `json:"records,omitempty"`
	RecordsUuid         *string `json:"records[].uuid,omitempty"`
	RecordsInstanceName *string `json:"records[].instanceName,omitempty"`
	RecordsInstanceId   *string `json:"records[].instanceId,omitempty"`
	RecordsInstanceUuid *string `json:"records[].instanceUuid,omitempty"`
	RecordsRegion       *string `json:"records[].region,omitempty"`
	RecordsZone         *string `json:"records[].zone,omitempty"`
	RecordsStatus       *string `json:"records[].status,omitempty"`
	RecordsCreateTime   *string `json:"records[].createTime,omitempty"`
	RecordsApplyTime    *string `json:"records[].applyTime,omitempty"`
	RecordsDeleted      *bool   `json:"records[].deleted,omitempty"`
	TotalCount          *int32  `json:"totalCount,omitempty"`
}

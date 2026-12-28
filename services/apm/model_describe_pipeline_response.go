package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribePipelineResponse struct {
	bce.BaseResponse
	Success          *bool         `json:"success,omitempty"`
	Code             *string       `json:"code,omitempty"`
	Message          *string       `json:"message,omitempty"`
	RequestId        *string       `json:"requestId,omitempty"`
	Id               *string       `json:"id,omitempty"`
	Name             *string       `json:"name,omitempty"`
	State            *string       `json:"state,omitempty"`
	Mode             *string       `json:"mode,omitempty"`
	BeginTimestamp   *string       `json:"beginTimestamp,omitempty"`
	EndTimestamp     *string       `json:"endTimestamp,omitempty"`
	ServiceNames     []*string     `json:"serviceNames,omitempty"`
	Query            *string       `json:"query,omitempty"`
	SourceLogStore   *LogStoreView `json:"sourceLogStore,omitempty"`
	ColumnMapping    *Mapping      `json:"columnMapping,omitempty"`
	DatasetId        *string       `json:"datasetId,omitempty"`
	DatasetName      *string       `json:"datasetName,omitempty"`
	CreatedTimestamp *string       `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string       `json:"updatedTimestamp,omitempty"`
	Granule          *string       `json:"granule,omitempty"`
}

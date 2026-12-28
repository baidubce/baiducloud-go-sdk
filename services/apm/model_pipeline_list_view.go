package apm

type PipelineListView struct {
	Id               *string `json:"id,omitempty"`
	Name             *string `json:"name,omitempty"`
	State            *string `json:"state,omitempty"`
	Mode             *string `json:"mode,omitempty"`
	BeginTimestamp   *string `json:"beginTimestamp,omitempty"`
	EndTimestamp     *string `json:"endTimestamp,omitempty"`
	DatasetId        *string `json:"datasetId,omitempty"`
	DatasetName      *string `json:"datasetName,omitempty"`
	CreatedTimestamp *string `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string `json:"updatedTimestamp,omitempty"`
	Granule          *string `json:"granule,omitempty"`
}

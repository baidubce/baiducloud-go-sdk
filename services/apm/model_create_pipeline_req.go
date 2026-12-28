package apm

type CreatePipelineReq struct {
	Name           *string   `json:"name,omitempty"`
	Granule        *string   `json:"granule,omitempty"`
	ServiceNames   []*string `json:"serviceNames,omitempty"`
	Query          *string   `json:"query,omitempty"`
	Mode           *string   `json:"mode,omitempty"`
	BeginTimestamp *string   `json:"beginTimestamp,omitempty"`
	EndTimestamp   *string   `json:"endTimestamp,omitempty"`
	ColumnMapping  *Mapping  `json:"columnMapping,omitempty"`
}

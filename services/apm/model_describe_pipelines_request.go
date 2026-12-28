package apm

type DescribePipelinesRequest struct {
	Name        *string `json:"name,omitempty"`
	DatasetName *string `json:"datasetName,omitempty"`
	Mode        *string `json:"mode,omitempty"`
	State       *string `json:"state,omitempty"`
	OrderBy     *string `json:"orderBy,omitempty"`
	Order       *string `json:"order,omitempty"`
	PageNo      *int32  `json:"pageNo,omitempty"`
	PageSize    *int32  `json:"pageSize,omitempty"`
}

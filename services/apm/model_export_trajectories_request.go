package apm

type ExportTrajectoriesRequest struct {
	BeginTime    *string   `json:"beginTime,omitempty"`
	EndTime      *string   `json:"endTime,omitempty"`
	Filters      []*Filter `json:"filters,omitempty"`
	OrderBy      *string   `json:"orderBy,omitempty"`
	Order        *string   `json:"order,omitempty"`
	ExportFormat *string   `json:"exportFormat,omitempty"`
	ExportCount  *int32    `json:"exportCount,omitempty"`
}

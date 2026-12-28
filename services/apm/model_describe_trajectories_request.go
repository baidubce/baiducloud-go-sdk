package apm

type DescribeTrajectoriesRequest struct {
	BeginTime *string   `json:"beginTime,omitempty"`
	EndTime   *string   `json:"endTime,omitempty"`
	Filters   []*Filter `json:"filters,omitempty"`
	OrderBy   *string   `json:"orderBy,omitempty"`
	Order     *string   `json:"order,omitempty"`
	Marker    *string   `json:"marker,omitempty"`
}

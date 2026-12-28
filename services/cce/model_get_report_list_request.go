package cce

type GetReportListRequest struct {
	ClusterID        *string `json:"-"`
	PageNo           *int32  `json:"-"`
	PageSize         *int32  `json:"-"`
	Order            *string `json:"-"`
	OrderBy          *string `json:"-"`
	InspectionType   *string `json:"-"`
	InspectionStatus *string `json:"-"`
}

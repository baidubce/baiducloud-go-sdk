package cce

type ListDiagnosisReportsRequest struct {
	ClusterID    *string `json:"-"`
	Type         *string `json:"-"`
	PageNo       *int32  `json:"-"`
	PageSize     *int32  `json:"-"`
	Order        *string `json:"-"`
	OrderBy      *string `json:"-"`
	ResultFilter *string `json:"-"`
}

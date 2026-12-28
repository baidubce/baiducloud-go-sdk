package cce

type GetReportByTaskIDRequest struct {
	ClusterID *string `json:"-"`
	TaskID    *string `json:"-"`
}

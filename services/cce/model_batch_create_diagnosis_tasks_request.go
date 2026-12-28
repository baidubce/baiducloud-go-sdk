package cce

type BatchCreateDiagnosisTasksRequest struct {
	ClusterID *string   `json:"-"`
	CceType   *string   `json:"type,omitempty"`
	Targets   []*Target `json:"targets,omitempty"`
}

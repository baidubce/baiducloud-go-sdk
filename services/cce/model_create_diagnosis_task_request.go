package cce

type CreateDiagnosisTaskRequest struct {
	ClusterID     *string        `json:"-"`
	CceType       *string        `json:"type,omitempty"`
	Target        *Target        `json:"target,omitempty"`
	ExistedOption *ExistedOption `json:"existedOption,omitempty"`
}

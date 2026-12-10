package nds

type ListDiagnosisRequest struct {
	Marker                  *string `json:"-"`
	MaxKeys                 *int32  `json:"-"`
	ResourceType            *string `json:"-"`
	DiagnosisInstanceStatus *string `json:"-"`
}

package aihc

type RoleBrief struct {
	Id           *string           `json:"id,omitempty"`
	RoleName     *string           `json:"roleName,omitempty"`
	WorkloadType *string           `json:"workloadType,omitempty"`
	ResourceSpec *ResourceSpec     `json:"resourceSpec,omitempty"`
	BriefStat    *ServiceBriefStat `json:"briefStat,omitempty"`
	CreatedAt    *int32            `json:"createdAt,omitempty"`
	UpdatedAt    *int32            `json:"updatedAt,omitempty"`
}

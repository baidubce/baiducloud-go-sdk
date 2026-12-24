package aihc

type CreateServiceRequest struct {
	ClientToken     *string           `json:"-"`
	Log             *LogConf          `json:"log,omitempty"`
	InstanceCount   *int32            `json:"instanceCount,omitempty"`
	Misc            *Misc             `json:"misc,omitempty"`
	ResourcePool    *ResourcePoolConf `json:"resourcePool,omitempty"`
	Deploy          *DeployConf       `json:"deploy,omitempty"`
	Name            *string           `json:"name,omitempty"`
	AcceleratorType *string           `json:"acceleratorType,omitempty"`
	WorkloadType    *string           `json:"workloadType,omitempty"`
	Containers      []*ContainerConf  `json:"containers,omitempty"`
	Storage         *StorageConf      `json:"storage,omitempty"`
	Access          *AccessConf       `json:"access,omitempty"`
	Hpa             *HPAConf          `json:"hpa,omitempty"`
	LlmScheduler    *LlmSchedulerConf `json:"llmScheduler,omitempty"`
	AlertConf       *AlertConf        `json:"alertConf,omitempty"`
	GroupName       *string           `json:"groupName,omitempty"`
	RoleName        *string           `json:"roleName,omitempty"`
	Description     *string           `json:"description,omitempty"`
}

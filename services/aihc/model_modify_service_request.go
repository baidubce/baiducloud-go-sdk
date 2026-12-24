package aihc

type ModifyServiceRequest struct {
	ServiceId       *string           `json:"-"`
	Description     *string           `json:"-"`
	Name            *string           `json:"name,omitempty"`
	AcceleratorType *string           `json:"acceleratorType,omitempty"`
	WorkloadType    *string           `json:"workloadType,omitempty"`
	InstanceCount   *int32            `json:"instanceCount,omitempty"`
	ResourcePool    *ResourcePoolConf `json:"resourcePool,omitempty"`
	Storage         *StorageConf      `json:"storage,omitempty"`
	Containers      []*ContainerConf  `json:"containers,omitempty"`
	Access          *AccessConf       `json:"access,omitempty"`
	Log             *LogConf          `json:"log,omitempty"`
	Deploy          *DeployConf       `json:"deploy,omitempty"`
	Misc            *Misc             `json:"misc,omitempty"`
	Hpa             *HPAConf          `json:"hpa,omitempty"`
	LlmScheduler    *LlmSchedulerConf `json:"llmScheduler,omitempty"`
	AlertConf       *AlertConf        `json:"alertConf,omitempty"`
	GroupName       *string           `json:"groupName,omitempty"`
	RoleName        *string           `json:"roleName,omitempty"`
}

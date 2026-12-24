package aihc

type GroupRoleConf struct {
	RoleName        *string               `json:"roleName,omitempty"`
	AcceleratorType *string               `json:"acceleratorType,omitempty"`
	WorkloadType    *string               `json:"workloadType,omitempty"`
	InstanceCount   *int32                `json:"instanceCount,omitempty"`
	ResourcePool    *RoleResourcePoolConf `json:"resourcePool,omitempty"`
	Storage         *StorageConf          `json:"storage,omitempty"`
	Containers      []*ContainerConf      `json:"containers,omitempty"`
	Log             *LogConf              `json:"log,omitempty"`
	Deploy          *DeployConf           `json:"deploy,omitempty"`
	Misc            *Misc                 `json:"misc,omitempty"`
	LlmScheduler    *LlmSchedulerConf     `json:"llmScheduler,omitempty"`
	AlertConf       *AlertConf            `json:"alertConf,omitempty"`
}

package cce

type InstanceResource struct {
	Cpu               *int32                 `json:"cpu,omitempty"`
	Mem               *int32                 `json:"mem,omitempty"`
	RootDiskType      *string                `json:"rootDiskType,omitempty"`
	RootDiskSize      *int32                 `json:"rootDiskSize,omitempty"`
	LocalDiskSize     *int32                 `json:"localDiskSize,omitempty"`
	CdsList           []*CDSConfig           `json:"cdsList,omitempty"`
	EphemeralDiskList []*EphemeralDiskConfig `json:"ephemeralDiskList,omitempty"`
	GpuType           *string                `json:"gpuType,omitempty"`
	GpuCount          *int32                 `json:"gpuCount,omitempty"`
	MachineSpec       *string                `json:"machineSpec,omitempty"`
	CpuThreadConfig   *string                `json:"cpuThreadConfig,omitempty"`
	NumaConfig        *string                `json:"numaConfig,omitempty"`
}

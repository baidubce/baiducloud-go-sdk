package cce

type BBCOption struct {
	ReserveData *bool   `json:"reserveData,omitempty"`
	RaidID      *string `json:"raidID,omitempty"`
	SysDiskSize *int32  `json:"sysDiskSize,omitempty"`
	Flavor      *string `json:"flavor,omitempty"`
	DiskInfo    *string `json:"diskInfo,omitempty"`
}

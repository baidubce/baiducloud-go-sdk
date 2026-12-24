package aihc

type StorageConf struct {
	ShmSize *int32        `json:"shmSize,omitempty"`
	Volumns []*VolumnConf `json:"volumns,omitempty"`
}

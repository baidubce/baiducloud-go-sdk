package aihc

type Misc struct {
	PodLabels      *map[string]string `json:"podLabels,omitempty"`
	PodAnnotations *map[string]string `json:"podAnnotations,omitempty"`
	GracePeriodSec *int32             `json:"gracePeriodSec,omitempty"`
	FedPodsPerIns  *int32             `json:"fedPodsPerIns,omitempty"`
	EnableRDMA     *bool              `json:"enableRDMA,omitempty"`
	PdMode         *PDMode            `json:"pdMode,omitempty"`
	KvCache        *KVCache           `json:"kvCache,omitempty"`
	Mig            *MigConf           `json:"mig,omitempty"`
}

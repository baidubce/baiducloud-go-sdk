package cfc

type UpdateFunctionConfigRequest struct {
	FunctionName       *string      `json:"-"`
	Qualifier          *string      `json:"-"`
	Version            *string      `json:"Version,omitempty"`
	Runtime            *string      `json:"Runtime,omitempty"`
	Description        *string      `json:"Description,omitempty"`
	Handler            *string      `json:"Handler,omitempty"`
	MemorySize         *int32       `json:"MemorySize,omitempty"`
	Timeout            *int32       `json:"Timeout,omitempty"`
	Environment        *Environment `json:"Environment,omitempty"`
	Role               *string      `json:"Role,omitempty"`
	LogType            *string      `json:"LogType,omitempty"`
	LogBosDir          *string      `json:"LogBosDir,omitempty"`
	BlsLogSet          *string      `json:"BlsLogSet,omitempty"`
	DeadLetterTopic    *string      `json:"DeadLetterTopic,omitempty"`
	VpcConfig          *VpcConfig   `json:"VpcConfig,omitempty"`
	PodConcurrentQuota *int32       `json:"PodConcurrentQuota,omitempty"`
	ServiceName        *string      `json:"ServiceName,omitempty"`
}

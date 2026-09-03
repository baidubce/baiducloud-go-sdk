package cfc

type UpdateFunctionConfigRequest struct {
	FunctionName    *string      `json:"-"`
	Timeout         *int32       `json:"Timeout,omitempty"`
	Description     *string      `json:"Description,omitempty"`
	Handler         *string      `json:"Handler,omitempty"`
	Runtime         *string      `json:"Runtime,omitempty"`
	Environment     *Environment `json:"Environment,omitempty"`
	MemorySize      *int32       `json:"MemorySize,omitempty"`
	LogType         *string      `json:"LogType,omitempty"`
	LogBosDir       *string      `json:"LogBosDir,omitempty"`
	VpcConfig       *VpcConfig   `json:"VpcConfig,omitempty"`
	DeadLetterTopic *string      `json:"DeadLetterTopic,omitempty"`
}

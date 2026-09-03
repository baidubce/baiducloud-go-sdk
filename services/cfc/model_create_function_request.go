package cfc

type CreateFunctionRequest struct {
	Code            *Code        `json:"Code,omitempty"`
	Description     *string      `json:"Description,omitempty"`
	Environment     *Environment `json:"Environment,omitempty"`
	FunctionName    *string      `json:"FunctionName,omitempty"`
	Handler         *string      `json:"Handler,omitempty"`
	MemorySize      *int32       `json:"MemorySize,omitempty"`
	Runtime         *string      `json:"Runtime,omitempty"`
	Timeout         *int32       `json:"Timeout,omitempty"`
	LogType         *string      `json:"LogType,omitempty"`
	LogBosDir       *string      `json:"LogBosDir,omitempty"`
	VpcConfig       *VpcConfig   `json:"VpcConfig,omitempty"`
	DeadLetterTopic *string      `json:"DeadLetterTopic,omitempty"`
}

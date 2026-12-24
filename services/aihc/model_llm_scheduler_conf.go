package aihc

type LlmSchedulerConf struct {
	Enable       *bool          `json:"enable,omitempty"`
	Replicas     *int32         `json:"replicas,omitempty"`
	ResourceSpec *SchedResSpec  `json:"resourceSpec,omitempty"`
	Policy       *string        `json:"policy,omitempty"`
	PdPolicy     *PdSchedPolicy `json:"pdPolicy,omitempty"`
	InferEngine  *string        `json:"inferEngine,omitempty"`
}

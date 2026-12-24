package aihc

type PublicModelConf struct {
	Enable   *bool   `json:"enable,omitempty"`
	ModelId  *string `json:"modelId,omitempty"`
	Engine   *string `json:"engine,omitempty"`
	Scenario *string `json:"scenario,omitempty"`
}

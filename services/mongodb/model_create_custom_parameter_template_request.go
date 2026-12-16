package mongodb

type CreateCustomParameterTemplateRequest struct {
	Name             *string `json:"name,omitempty"`
	ClusterType      *string `json:"clusterType,omitempty"`
	EngineVersion    *string `json:"engineVersion,omitempty"`
	Description      *string `json:"description,omitempty"`
	SourceTemplateId *string `json:"sourceTemplateId,omitempty"`
	Parameters       *Array  `json:"parameters,omitempty"`
	ParametersName   *string `json:"parameters[].name,omitempty"`
	ParametersValue  *string `json:"parameters[].value,omitempty"`
}

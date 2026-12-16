package mongodb

type QueryParameterTemplateListRequest struct {
	Type          *string `json:"-"`
	ClusterType   *string `json:"-"`
	EngineVersion *string `json:"-"`
}

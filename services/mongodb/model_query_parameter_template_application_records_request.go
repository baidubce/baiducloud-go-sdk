package mongodb

type QueryParameterTemplateApplicationRecordsRequest struct {
	TemplateId *string `json:"-"`
	PageNo     *int32  `json:"-"`
	PageSize   *int32  `json:"-"`
}

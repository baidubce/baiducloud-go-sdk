package mongodb

type BindUnbindTagsRequest struct {
	Action       *string `json:"-"`
	DbInstanceId *string `json:"dbInstanceId,omitempty"`
	Tags         []*Tag  `json:"tags,omitempty"`
}

package mongodb

type UpdateTagBindingRelationshipRequest struct {
	DbInstanceId *string `json:"dbInstanceId,omitempty"`
	Tags         []*Tag  `json:"tags,omitempty"`
}

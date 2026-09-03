package cfc

type DeleteTriggerRequest struct {
	Target     *string `json:"-"`
	Source     *string `json:"-"`
	RelationId *string `json:"-"`
}

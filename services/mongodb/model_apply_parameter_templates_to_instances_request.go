package mongodb

type ApplyParameterTemplatesToInstancesRequest struct {
	InstanceId    *string `json:"-"`
	TemplateId    *string `json:"templateId,omitempty"`
	ExecutionMode *string `json:"executionMode,omitempty"`
}

package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryParameterTemplateDetailsResponse struct {
	bce.BaseResponse
	ParameterTemplate              *interface{} `json:"parameterTemplate,omitempty"`
	ParameterTemplateUuid          *string      `json:"parameterTemplate.uuid,omitempty"`
	ParameterTemplateName          *string      `json:"parameterTemplate.name,omitempty"`
	ParameterTemplateClusterType   *string      `json:"parameterTemplate.clusterType,omitempty"`
	ParameterTemplateEngineVersion *string      `json:"parameterTemplate.engineVersion,omitempty"`
	ParameterTemplateDescription   *string      `json:"parameterTemplate.description,omitempty"`
	ParameterTemplateType          *string      `json:"parameterTemplate.type,omitempty"`
	ParameterTemplateParameters    *Array       `json:"parameterTemplate.parameters,omitempty"`
	ParameterTemplateNeedRestart   *bool        `json:"parameterTemplate.needRestart,omitempty"`
	ParameterTemplateCreateTime    *string      `json:"parameterTemplate.createTime,omitempty"`
	ParameterTemplateLastModify    *string      `json:"parameterTemplate.lastModify,omitempty"`
}

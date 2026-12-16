package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryParameterTemplateListResponse struct {
	bce.BaseResponse
	Templates               []*interface{} `json:"templates,omitempty"`
	TemplatesUuid           *string        `json:"templates[].uuid,omitempty"`
	TemplatesName           *string        `json:"templates[].name,omitempty"`
	TemplatesClusterType    *string        `json:"templates[].clusterType,omitempty"`
	TemplatesEngineVersion  *string        `json:"templates[].engineVersion,omitempty"`
	TemplatesDescription    *string        `json:"templates[].description,omitempty"`
	TemplatesType           *string        `json:"templates[].type,omitempty"`
	TemplatesParameterCount *int32         `json:"templates[].parameterCount,omitempty"`
	TemplatesNeedRestart    *bool          `json:"templates[].needRestart,omitempty"`
	TemplatesCreateTime     *string        `json:"templates[].createTime,omitempty"`
	TemplatesLastModify     *string        `json:"templates[].lastModify,omitempty"`
}

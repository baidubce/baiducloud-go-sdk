package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateAliasResponse struct {
	bce.BaseResponse
	Id                       *int64              `json:"Id,omitempty"`
	AliasBrn                 *string             `json:"AliasBrn,omitempty"`
	AliasArn                 *string             `json:"AliasArn,omitempty"`
	FunctionName             *string             `json:"FunctionName,omitempty"`
	FunctionVersion          *string             `json:"FunctionVersion,omitempty"`
	Name                     *string             `json:"Name,omitempty"`
	Description              *string             `json:"Description,omitempty"`
	Uid                      *string             `json:"Uid,omitempty"`
	UpdatedAt                *string             `json:"UpdatedAt,omitempty"`
	CreatedAt                *string             `json:"CreatedAt,omitempty"`
	AdditionalVersionWeights *map[string]float64 `json:"AdditionalVersionWeights,omitempty"`
}

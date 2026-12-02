package bls

type FunctionDesc struct {
	FuncName        *string             `json:"funcName,omitempty"`
	FuncUseDesc     *string             `json:"funcUseDesc,omitempty"`
	FuncSyntaxDesc  *string             `json:"funcSyntaxDesc,omitempty"`
	ReturnType      *string             `json:"returnType,omitempty"`
	FuncType        *string             `json:"funcType,omitempty"`
	IsVariadic      *bool               `json:"isVariadic,omitempty"`
	MaxArgumentSize *int32              `json:"maxArgumentSize,omitempty"`
	Arguments       []*FunctionArgument `json:"arguments,omitempty"`
	FuncDemo        *string             `json:"funcDemo,omitempty"`
}

package bls

type FunctionArgument struct {
	ArgName         *string `json:"argName,omitempty"`
	ArgDesc         *string `json:"argDesc,omitempty"`
	ArgIndex        *int32  `json:"argIndex,omitempty"`
	ArgValueType    *string `json:"argValueType,omitempty"`
	ArgValueDefault *string `json:"argValueDefault,omitempty"`
	ArgValueScope   *string `json:"argValueScope,omitempty"`
	IsNecessary     *bool   `json:"isNecessary,omitempty"`
}

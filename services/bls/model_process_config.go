package bls

type ProcessConfig struct {
	SampleLog        *string           `json:"sampleLog,omitempty"`
	Regex            *string           `json:"regex,omitempty"`
	Separator        *string           `json:"separator,omitempty"`
	Quote            *string           `json:"quote,omitempty"`
	KvKeyIndex       *int32            `json:"kvKeyIndex,omitempty"`
	KvValueIndex     *int32            `json:"kvValueIndex,omitempty"`
	Renames          []*RenamePair     `json:"renames,omitempty"`
	Collect          []*FieldRegexRule `json:"collect,omitempty"`
	Drop             []*FieldRegexRule `json:"drop,omitempty"`
	Field            *string           `json:"field,omitempty"`
	Mode             *string           `json:"mode,omitempty"`
	Match            *string           `json:"match,omitempty"`
	Replacement      *string           `json:"replacement,omitempty"`
	Result           *string           `json:"result,omitempty"`
	Key              *string           `json:"key,omitempty"`
	Iv               *string           `json:"iv,omitempty"`
	PadStyle         *string           `json:"padStyle,omitempty"`
	InputFormat      *string           `json:"inputFormat,omitempty"`
	OutputFormat     *string           `json:"outputFormat,omitempty"`
	CustomSeparator  *string           `json:"customSeparator,omitempty"`
	Keys             *string           `json:"keys,omitempty"`
	DataType         *string           `json:"dataType,omitempty"`
	DiscardOnFailure *bool             `json:"discardOnFailure,omitempty"`
	KeepOriginal     *bool             `json:"keepOriginal,omitempty"`
}

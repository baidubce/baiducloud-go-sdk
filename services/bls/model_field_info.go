package bls

type FieldInfo struct {
	FieldName  *string      `json:"fieldName,omitempty"`
	FieldType  *string      `json:"fieldType,omitempty"`
	FieldValue *interface{} `json:"fieldValue,omitempty"`
}

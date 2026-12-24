package waf

// WafType the model 'WafType'
type WafType string

// List of WafType
const (
	WafTypeSaas   WafType = "saas"
	WafTypeNative WafType = "native"
	WafTypeCdn    WafType = "cdn"
)

// All allowed values of WafType enum
var AllowedWafTypeEnumValues = []WafType{
	"saas",
	"native",
	"cdn",
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v WafType) IsValid() bool {
	for _, existing := range AllowedWafTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

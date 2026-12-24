package waf

// HcStatus the model 'HcStatus'
type HcStatus int32

// List of HcStatus
const (
	HcStatusValue1 HcStatus = 1
	HcStatusValue2 HcStatus = 2
	HcStatusValue3 HcStatus = 3
)

// All allowed values of HcStatus enum
var AllowedHcStatusEnumValues = []HcStatus{
	1,
	2,
	3,
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v HcStatus) IsValid() bool {
	for _, existing := range AllowedHcStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

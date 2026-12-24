package waf

// DefenseSwitch the model 'DefenseSwitch'
type DefenseSwitch int32

// List of DefenseSwitch
const (
	DefenseSwitchValue0 DefenseSwitch = 0
	DefenseSwitchValue1 DefenseSwitch = 1
	DefenseSwitchValue2 DefenseSwitch = 2
)

// All allowed values of DefenseSwitch enum
var AllowedDefenseSwitchEnumValues = []DefenseSwitch{
	0,
	1,
	2,
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v DefenseSwitch) IsValid() bool {
	for _, existing := range AllowedDefenseSwitchEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

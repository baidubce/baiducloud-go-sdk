package waf

// Action the model 'Action'
type Action string

// List of Action
const (
	ActionLog                 Action = "log"
	ActionDeny                Action = "deny"
	ActionBlockForbidden      Action = "block_forbidden"
	ActionSliderCaptcha       Action = "slider_captcha"
	ActionStrictSliderCaptcha Action = "strict_slider_captcha"
	ActionHusc                Action = "husc"
	ActionSigchl              Action = "sigchl"
	ActionSourceMark          Action = "source_mark"
)

// All allowed values of Action enum
var AllowedActionEnumValues = []Action{
	"log",
	"deny",
	"block_forbidden",
	"slider_captcha",
	"strict_slider_captcha",
	"husc",
	"sigchl",
	"source_mark",
}

// IsValid return true if the value is valid for the enum, false otherwise
func (v Action) IsValid() bool {
	for _, existing := range AllowedActionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

package waf

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "waf." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_WAF = "waf"

	CONSTANT_CUSTOM_RULES = "customRules"

	CONSTANT_LIST = "list"

	CONSTANT_DOMAIN = "domain"

	CONSTANT_INSTANCE = "instance"

	CONSTANT_WHITE_RULES = "whiteRules"
)

// Client of waf service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getCustomRuleListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_WAF + bce.URI_PREFIX + CONSTANT_CUSTOM_RULES + bce.URI_PREFIX + CONSTANT_LIST
}
func getDomainListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_WAF + bce.URI_PREFIX + CONSTANT_DOMAIN + bce.URI_PREFIX + CONSTANT_LIST
}
func getInstanceListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_WAF + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_LIST
}
func getWhiteRuleListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_WAF + bce.URI_PREFIX + CONSTANT_WHITE_RULES + bce.URI_PREFIX + CONSTANT_LIST
}

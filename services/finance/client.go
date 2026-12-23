package finance

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "finance." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_BILL = "bill"

	CONSTANT_SHARE = "share"

	CONSTANT_RESOURCE = "resource"

	CONSTANT_MONTH = "month"

	CONSTANT_RENEW = "renew"

	CONSTANT_LIST = "list"

	CONSTANT_SUMMARY = "summary"

	CONSTANT_COST = "cost"

	CONSTANT_SPLIT = "split"

	CONSTANT_RULE = "rule"

	CONSTANT_CREATE = "create"

	CONSTANT_CHARGEITEM = "chargeitem"
)

// Client of finance service is a kind of BceClient, so derived from BceClient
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

func getCreateRenewResourceRuleUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RENEW + bce.URI_PREFIX + CONSTANT_RESOURCE + bce.URI_PREFIX + CONSTANT_RULE + bce.URI_PREFIX + CONSTANT_CREATE
}
func getGetRenewResourceListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RENEW + bce.URI_PREFIX + CONSTANT_RESOURCE + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryChargeItemBillUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_RESOURCE + bce.URI_PREFIX + CONSTANT_CHARGEITEM
}
func getQueryCostShareBillUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_SHARE + bce.URI_PREFIX + CONSTANT_BILL
}
func getQueryCostSplitBillUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_COST + bce.URI_PREFIX + CONSTANT_SPLIT + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryMonthlyProductBillUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_MONTH + bce.URI_PREFIX + CONSTANT_SUMMARY
}
func getQueryResourceMonthBillUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_BILL + bce.URI_PREFIX + CONSTANT_RESOURCE + bce.URI_PREFIX + CONSTANT_MONTH
}

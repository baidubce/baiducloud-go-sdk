package kmssample

import (
	"fmt"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/kms"
)

func GetParametersForImport() {
	endpoint := kms.DEFAULT_ENDPOINT

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := kms.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	getParametersForImportRequest := &kms.GetParametersForImportRequest{
		KeyId:             util.PtrString("Your Key ID"),
		WrappingAlgorithm: util.PtrString("RSAES_PKCS1_V1_5"),
		WrappingKeySpec:   util.PtrString("RSA_2048"),
		PublicKeyEncoding: util.PtrString("BASE64"),
	}
	result, err := client.GetParametersForImport(getParametersForImportRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	fmt.Println("import token valid until:", util.StringValue(result.TokenValidTill))
}

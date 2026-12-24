package cfcsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
	"io"
	"os"
)

func Invocations() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	body, err := os.Open("path/to/your/file")
	if err != nil {
		fmt.Println("open file err:", err)
		return
	}
	defer body.Close()
	invocationsRequest := &cfc.InvocationsRequest{
		FunctionName:   util.PtrString(""),
		InvocationType: util.PtrString(""),
		LogType:        util.PtrString(""),
		Qualifier:      util.PtrString(""),
		Body:           body,
	}
	result, err := client.Invocations(invocationsRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	defer result.ObjectContent.Close()
	io.Copy(os.Stdout, result.ObjectContent)
}

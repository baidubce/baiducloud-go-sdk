package apmsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
	"io"
	"os"
)

func ExportTrajectories() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	exportTrajectoriesRequest := &apm.ExportTrajectoriesRequest{
		BeginTime:    util.PtrString(""),
		EndTime:      util.PtrString(""),
		Filters:      []*apm.Filter{},
		OrderBy:      util.PtrString(""),
		Order:        util.PtrString(""),
		ExportFormat: util.PtrString(""),
		ExportCount:  util.PtrInt32(int32(0)),
	}
	result, err := client.ExportTrajectories(exportTrajectoriesRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	defer result.ObjectContent.Close()
	io.Copy(os.Stdout, result.ObjectContent)
}

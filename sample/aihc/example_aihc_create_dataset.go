package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func CreateDataset() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	InitVersionEntry := &aihc.DatasetVersionEntry{
		Id:          util.PtrString(""),
		Version:     util.PtrString(""),
		Description: util.PtrString(""),
		StoragePath: util.PtrString(""),
		MountPath:   util.PtrString(""),
		CreateUser:  util.PtrString(""),
	}
	createDatasetRequest := &aihc.CreateDatasetRequest{
		Name:             util.PtrString(""),
		StorageType:      util.PtrString(""),
		StorageInstance:  util.PtrString(""),
		ImportFormat:     util.PtrString(""),
		Description:      util.PtrString(""),
		Owner:            util.PtrString(""),
		VisibilityScope:  util.PtrString(""),
		VisibilityUser:   []*aihc.PermissionEntry{},
		VisibilityGroup:  []*aihc.PermissionEntry{},
		InitVersionEntry: InitVersionEntry,
	}
	result, err := client.CreateDataset(createDatasetRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
}

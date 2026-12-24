package kms

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/core/util/log"
)

var (
	KMS_CLIENT *Client
)

// For security reason, ak/sk should not hard write here.
type Conf struct {
	AK       string
	SK       string
	Endpoint string
}

func init() {
	_, f, _, _ := runtime.Caller(0)
	conf := filepath.Join(filepath.Dir(f), "config.json")
	fp, err := os.Open(conf)
	if err != nil {
		log.Fatal("config json file of ak/sk not given:", conf)
		os.Exit(1)
	}
	decoder := json.NewDecoder(fp)
	confObj := &Conf{}
	decoder.Decode(confObj)

	// ==== AK/SK 鉴权 ====
	KMS_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

	log.SetLogLevel(log.WARN)
}

// ExpectEqual is the helper function for test each case
func ExpectEqual(alert func(format string, args ...interface{}),
	expected interface{}, actual interface{}) bool {
	expectedValue, actualValue := reflect.ValueOf(expected), reflect.ValueOf(actual)
	equal := false
	switch {
	case expected == nil && actual == nil:
		return true
	case expected != nil && actual == nil:
		equal = expectedValue.IsNil()
	case expected == nil && actual != nil:
		equal = actualValue.IsNil()
	default:
		if actualType := reflect.TypeOf(actual); actualType != nil {
			if expectedValue.IsValid() && expectedValue.Type().ConvertibleTo(actualType) {
				equal = reflect.DeepEqual(expectedValue.Convert(actualType).Interface(), actual)
			}
		}
	}
	if !equal {
		_, file, line, _ := runtime.Caller(1)
		alert("%s:%d: missmatch, expect %v but %v", file, line, expected, actual)
		return false
	}
	return true
}

func TestClient_CalculateDigest(t *testing.T) {
	calculateDigestRequest := &CalculateDigestRequest{
		Action:        util.PtrString(""),
		KeyId:         util.PtrString(""),
		Message:       util.PtrString(""),
		Algorithm:     util.PtrString(""),
		MessageNum:    util.PtrInt32(int32(0)),
		MessageSum:    util.PtrInt32(int32(0)),
		HashContextIn: util.PtrString(""),
	}
	result := &CalculateDigestResponse{}
	result, err := KMS_CLIENT.CalculateDigest(calculateDigestRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CancelKeyDeletion(t *testing.T) {
	cancelKeyDeletionRequest := &CancelKeyDeletionRequest{
		Action: util.PtrString(""),
		KeyId:  util.PtrString(""),
	}
	err := KMS_CLIENT.CancelKeyDeletion(cancelKeyDeletionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateKey(t *testing.T) {
	createKeyRequest := &CreateKeyRequest{
		Action:      util.PtrString(""),
		KeySpec:     util.PtrString(""),
		ProtectedBy: util.PtrString(""),
		Origin:      util.PtrString(""),
		Description: util.PtrString(""),
		KeyUsage:    util.PtrString(""),
		RotateCycle: util.PtrInt32(int32(0)),
	}
	result := &CreateKeyResponse{}
	result, err := KMS_CLIENT.CreateKey(createKeyRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateSecret(t *testing.T) {
	createSecretRequest := &CreateSecretRequest{
		Action:           util.PtrString(""),
		SecreteName:      util.PtrString(""),
		SecretType:       util.PtrString(""),
		SecretData:       util.PtrString(""),
		KmsKeyId:         util.PtrString(""),
		RdsInstanceId:    util.PtrString(""),
		BccInstanceId:    util.PtrString(""),
		Description:      util.PtrString(""),
		RotateEnable:     util.PtrBool(false),
		RotateInterval:   util.PtrInt32(int32(0)),
		SecretVersion:    util.PtrString(""),
		Accounts:         []*AccountModel{},
		AccountsAccount:  util.PtrString(""),
		AccountsPassword: util.PtrString(""),
		UserName:         util.PtrString(""),
		Password:         util.PtrString(""),
		PrivateKey:       util.PtrString(""),
		PublicKey:        util.PtrString(""),
	}
	result := &CreateSecretResponse{}
	result, err := KMS_CLIENT.CreateSecret(createSecretRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_Decrypt(t *testing.T) {
	decryptRequest := &DecryptRequest{
		Action:        util.PtrString(""),
		KeyId:         util.PtrString(""),
		Ciphertext:    util.PtrString(""),
		AlgorithmMode: util.PtrString(""),
	}
	result := &DecryptResponse{}
	result, err := KMS_CLIENT.Decrypt(decryptRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DescribeKey(t *testing.T) {
	describeKeyRequest := &DescribeKeyRequest{
		Action: util.PtrString(""),
		KeyId:  util.PtrString(""),
	}
	result := &DescribeKeyResponse{}
	result, err := KMS_CLIENT.DescribeKey(describeKeyRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DisableKey(t *testing.T) {
	disableKeyRequest := &DisableKeyRequest{
		Action: util.PtrString(""),
		KeyId:  util.PtrString(""),
	}
	err := KMS_CLIENT.DisableKey(disableKeyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_EnableKey(t *testing.T) {
	enableKeyRequest := &EnableKeyRequest{
		Action: util.PtrString(""),
		KeyId:  util.PtrString(""),
	}
	err := KMS_CLIENT.EnableKey(enableKeyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_EnableRotation(t *testing.T) {
	enableRotationRequest := &EnableRotationRequest{
		Action:      util.PtrString(""),
		KeyId:       util.PtrString(""),
		RotateCycle: util.PtrInt32(int32(0)),
	}
	result := &EnableRotationResponse{}
	result, err := KMS_CLIENT.EnableRotation(enableRotationRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_Encrypt(t *testing.T) {
	encryptRequest := &EncryptRequest{
		Action:        util.PtrString(""),
		KeyId:         util.PtrString(""),
		Plaintext:     util.PtrString(""),
		AlgorithmMode: util.PtrString(""),
	}
	result := &EncryptResponse{}
	result, err := KMS_CLIENT.Encrypt(encryptRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GenerateDataKey(t *testing.T) {
	generateDataKeyRequest := &GenerateDataKeyRequest{
		Action:        util.PtrString(""),
		KeyId:         util.PtrString(""),
		KeySpec:       util.PtrString(""),
		NumberOfBytes: util.PtrInt32(int32(0)),
	}
	result := &GenerateDataKeyResponse{}
	result, err := KMS_CLIENT.GenerateDataKey(generateDataKeyRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetParametersForImport(t *testing.T) {
	getParametersForImportRequest := &GetParametersForImportRequest{
		Action:            util.PtrString(""),
		KeyId:             util.PtrString(""),
		WrappingAlgorithm: util.PtrString(""),
		WrappingKeySpec:   util.PtrString(""),
		PublicKeyEncoding: util.PtrString(""),
	}
	result := &GetParametersForImportResponse{}
	result, err := KMS_CLIENT.GetParametersForImport(getParametersForImportRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetSecretInfo(t *testing.T) {
	getSecretInfoRequest := &GetSecretInfoRequest{
		Action:   util.PtrString(""),
		SecretId: util.PtrString(""),
	}
	result := &GetSecretInfoResponse{}
	result, err := KMS_CLIENT.GetSecretInfo(getSecretInfoRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetSecretValue(t *testing.T) {
	getSecretValueRequest := &GetSecretValueRequest{
		Action:        util.PtrString(""),
		SecretId:      util.PtrString(""),
		SecretVersion: util.PtrString(""),
		SecretStage:   util.PtrString(""),
	}
	result := &GetSecretValueResponse{}
	result, err := KMS_CLIENT.GetSecretValue(getSecretValueRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ImportAsymmetricKey(t *testing.T) {
	importAsymmetricKeyRequest := &ImportAsymmetricKeyRequest{
		Action:                             util.PtrString(""),
		KeyId:                              util.PtrString(""),
		ImportToken:                        util.PtrString(""),
		EncryptedKeyEncryptionKey:          util.PtrString(""),
		AsymmetricKeySpec:                  util.PtrString(""),
		AsymmetricKeyUsage:                 util.PtrString(""),
		EncryptedRsaKey:                    nil,
		EncryptedRsaKeyPublicKeyDer:        util.PtrString(""),
		EncryptedRsaKeyEncryptedD:          util.PtrString(""),
		EncryptedRsaKeyEncryptedP:          util.PtrString(""),
		EncryptedRsaKeyEncryptedQ:          util.PtrString(""),
		EncryptedRsaKeyEncryptedDp:         util.PtrString(""),
		EncryptedRsaKeyEncryptedDq:         util.PtrString(""),
		EncryptedRsaKeyEncryptedQinv:       util.PtrString(""),
		EncryptedSm2Key:                    nil,
		EncryptedSm2KeyPublicKeyDer:        util.PtrString(""),
		EncryptedSm2KeyEncryptedPrivateKey: util.PtrString(""),
	}
	err := KMS_CLIENT.ImportAsymmetricKey(importAsymmetricKeyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ImportKey(t *testing.T) {
	importKeyRequest := &ImportKeyRequest{
		Action:       util.PtrString(""),
		KeyId:        util.PtrString(""),
		ImportToken:  util.PtrString(""),
		EncryptedKey: util.PtrString(""),
		KeySpec:      util.PtrString(""),
		KeyUsage:     util.PtrString(""),
	}
	err := KMS_CLIENT.ImportKey(importKeyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListSecrets(t *testing.T) {
	listSecretsRequest := &ListSecretsRequest{
		Action:             util.PtrString(""),
		PageNo:             util.PtrInt32(int32(0)),
		PageSize:           util.PtrInt32(int32(0)),
		Filters:            []*interface{}{},
		FiltersKeywordType: util.PtrString(""),
		FiltersKeyword:     []*string{},
	}
	result := &ListSecretsResponse{}
	result, err := KMS_CLIENT.ListSecrets(listSecretsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_PutSecretValue(t *testing.T) {
	putSecretValueRequest := &PutSecretValueRequest{
		Action:        util.PtrString(""),
		SecretId:      util.PtrString(""),
		SecretVersion: util.PtrString(""),
		SecretData:    util.PtrString(""),
	}
	result := &PutSecretValueResponse{}
	result, err := KMS_CLIENT.PutSecretValue(putSecretValueRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ScheduleKeyDeletion(t *testing.T) {
	scheduleKeyDeletionRequest := &ScheduleKeyDeletionRequest{
		Action:              util.PtrString(""),
		KeyId:               util.PtrString(""),
		PendingWindowInDays: util.PtrInt32(int32(0)),
	}
	result := &ScheduleKeyDeletionResponse{}
	result, err := KMS_CLIENT.ScheduleKeyDeletion(scheduleKeyDeletionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_Sign(t *testing.T) {
	signRequest := &SignRequest{
		Action:      util.PtrString(""),
		KeyId:       util.PtrString(""),
		Algorithm:   util.PtrString(""),
		Message:     util.PtrString(""),
		KeyVersion:  util.PtrString(""),
		MessageType: util.PtrString(""),
	}
	result := &SignResponse{}
	result, err := KMS_CLIENT.Sign(signRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_Verify(t *testing.T) {
	verifyRequest := &VerifyRequest{
		Action:      util.PtrString(""),
		KeyId:       util.PtrString(""),
		Algorithm:   util.PtrString(""),
		Signature:   util.PtrString(""),
		Message:     util.PtrString(""),
		KeyVersion:  util.PtrString(""),
		MessageType: util.PtrString(""),
	}
	result := &VerifyResponse{}
	result, err := KMS_CLIENT.Verify(verifyRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}

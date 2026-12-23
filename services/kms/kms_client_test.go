package kms

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

func TestNewClient(t *testing.T) {
	c, err := NewClient("test-ak", "test-sk", "")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Config.Endpoint; got != "https://bkm.bj.baidubce.com" {
		t.Errorf("unexpected default endpoint %q", got)
	}
	for _, pair := range [][2]string{{"", "test-sk"}, {"test-ak", ""}} {
		if _, err := NewClient(pair[0], pair[1], ""); err == nil {
			t.Error("accepted empty credential")
		}
	}
}

func TestClientRequests(t *testing.T) {
	s, i := util.PtrString, util.PtrInt32
	const key = `{"keyId":"k"}`
	const meta = `{"keyMetadata":{"keyId":"k","keyState":"enabled","rotateCycle":30,"nextRotateTime":"2027-01-01T00:00:00Z","deletionDate":"2027-02-01T00:00:00Z"}}`
	tests := []struct {
		action, path string
		body, reply  string
		call         func(*Client) (interface{}, error)
	}{
		{
			action: "CreateKey", path: "/",
			body:  `{"keySpec":"AES_256","protectedBy":"HSM","origin":"BAIDU_KMS","description":"test"}`,
			reply: meta,
			call: func(c *Client) (interface{}, error) {
				return c.CreateKey(&CreateKeyRequest{
					KeySpec:     s("AES_256"),
					ProtectedBy: s("HSM"),
					Origin:      s("BAIDU_KMS"),
					Description: s("test"),
				})
			},
		},
		{
			action: "DescribeKey", path: "/",
			body:  key,
			reply: meta,
			call: func(c *Client) (interface{}, error) {
				return c.DescribeKey(&DescribeKeyRequest{Action: s("CreateKey"), KeyId: s("k")})
			},
		},
		{
			action: "DisableKey", path: "/",
			body:  key,
			reply: "",
			call: func(c *Client) (interface{}, error) {
				return nil, c.DisableKey(&DisableKeyRequest{KeyId: s("k")})
			},
		},
		{
			action: "EnableKey", path: "/",
			body:  key,
			reply: "",
			call: func(c *Client) (interface{}, error) {
				return nil, c.EnableKey(&EnableKeyRequest{KeyId: s("k")})
			},
		},
		{
			action: "EnableRotation", path: "/",
			body:  `{"keyId":"k","rotateCycle":30}`,
			reply: `{"success":1}`,
			call: func(c *Client) (interface{}, error) {
				return c.EnableRotation(&EnableRotationRequest{KeyId: s("k"), RotateCycle: i(30)})
			},
		},
		{
			action: "ScheduleKeyDeletion", path: "/",
			body:  `{"keyId":"k","pendingWindowInDays":7}`,
			reply: `{"keyId":"k","deletionDate":"2026-12-31T00:00:00Z"}`,
			call: func(c *Client) (interface{}, error) {
				return c.ScheduleKeyDeletion(&ScheduleKeyDeletionRequest{KeyId: s("k"), PendingWindowInDays: i(7)})
			},
		},
		{
			action: "CancelKeyDeletion", path: "/",
			body:  key,
			reply: "",
			call: func(c *Client) (interface{}, error) {
				return nil, c.CancelKeyDeletion(&CancelKeyDeletionRequest{KeyId: s("k")})
			},
		},
		{
			action: "Encrypt", path: "/",
			body:  `{"keyId":"k","plaintext":"dGVzdA==","algorithmMode":"GCM"}`,
			reply: `{"keyId":"k","ciphertext":"Y3Q="}`,
			call: func(c *Client) (interface{}, error) {
				return c.Encrypt(&EncryptRequest{KeyId: s("k"), Plaintext: s("dGVzdA=="), AlgorithmMode: s("GCM")})
			},
		},
		{
			action: "Decrypt", path: "/",
			body:  `{"keyId":"k","ciphertext":"Y3Q="}`,
			reply: `{"keyId":"k","plaintext":"dGVzdA=="}`,
			call: func(c *Client) (interface{}, error) {
				return c.Decrypt(&DecryptRequest{KeyId: s("k"), Ciphertext: s("Y3Q=")})
			},
		},
		{
			action: "GenerateDataKey", path: "/",
			body:  `{"keyId":"k","numberOfBytes":16}`,
			reply: `{"keyId":"k","plaintext":"dGVzdA==","ciphertext":"Y3Q="}`,
			call: func(c *Client) (interface{}, error) {
				return c.GenerateDataKey(&GenerateDataKeyRequest{KeyId: s("k"), NumberOfBytes: i(16)})
			},
		},
		{
			action: "CalculateDigest", path: "/",
			body:  `{"keyId":"k","message":"dGVzdA==","algorithm":"SM3","messageNum":1,"messageSum":1}`,
			reply: `{"keyId":"k","digest":"ZA==","hashContextIn":""}`,
			call: func(c *Client) (interface{}, error) {
				return c.CalculateDigest(&CalculateDigestRequest{
					KeyId:      s("k"),
					Message:    s("dGVzdA=="),
					Algorithm:  s("SM3"),
					MessageNum: i(1),
					MessageSum: i(1),
				})
			},
		},
		{
			action: "Sign", path: "/",
			body:  `{"keyId":"k","algorithm":"RSA_PKCS1_SHA_256","message":"dGVzdA==","messageType":"RAW"}`,
			reply: `{"keyId":"k","keyVersion":"1","signature":"c2ln"}`,
			call: func(c *Client) (interface{}, error) {
				return c.Sign(&SignRequest{
					KeyId:       s("k"),
					Algorithm:   s("RSA_PKCS1_SHA_256"),
					Message:     s("dGVzdA=="),
					MessageType: s("RAW"),
				})
			},
		},
		{
			action: "Verify", path: "/",
			body:  `{"keyId":"k","algorithm":"RSA_PKCS1_SHA_256","message":"dGVzdA==","signature":"c2ln"}`,
			reply: `{"keyId":"k","keyVersion":"1","signatureValid":false}`,
			call: func(c *Client) (interface{}, error) {
				return c.Verify(&VerifyRequest{
					KeyId:     s("k"),
					Algorithm: s("RSA_PKCS1_SHA_256"),
					Message:   s("dGVzdA=="),
					Signature: s("c2ln"),
				})
			},
		},
		{
			action: "GetParametersForImport", path: "/",
			body:  `{"keyId":"k","wrappingAlgorithm":"RSAES_PKCS1_V1_5","wrappingKeySpec":"RSA_2048"}`,
			reply: `{"keyId":"k","importToken":"demo","publicKey":"fake","tokenValidTill":"2026-12-31T00:00:00Z"}`,
			call: func(c *Client) (interface{}, error) {
				return c.GetParametersForImport(&GetParametersForImportRequest{
					KeyId:             s("k"),
					WrappingAlgorithm: s("RSAES_PKCS1_V1_5"),
					WrappingKeySpec:   s("RSA_2048"),
				})
			},
		},
		{
			action: "ImportKey", path: "/",
			body:  `{"keyId":"k","importToken":"demo","encryptedKey":"Y3Q="}`,
			reply: "",
			call: func(c *Client) (interface{}, error) {
				return nil, c.ImportKey(&ImportKeyRequest{KeyId: s("k"), ImportToken: s("demo"), EncryptedKey: s("Y3Q=")})
			},
		},
		{
			action: "ImportAsymmetricKey", path: "/",
			body:  `{"keyId":"k","importToken":"demo","encryptedKeyEncryptionKey":"Y3Q=","encryptedRsaKey":{"publicKeyDer":"demo"}}`,
			reply: "",
			call: func(c *Client) (interface{}, error) {
				return nil, c.ImportAsymmetricKey(&ImportAsymmetricKeyRequest{
					KeyId:                     s("k"),
					ImportToken:               s("demo"),
					EncryptedKeyEncryptionKey: s("Y3Q="),
					EncryptedRsaKey:           &EncryptedRsaKey{PublicKeyDer: s("demo")},
				})
			},
		},
		{
			action: "ListSecrets", path: "/ssm",
			body:  `{"pageNo":1,"pageSize":1,"filters":[{"keywordType":"SecretType","keyword":["Generic"]}]}`,
			reply: `{"pageNumber":1,"pageSize":1,"totalCount":1,"secretsList":[{"SecretId":"s"}]}`,
			call: func(c *Client) (interface{}, error) {
				return c.ListSecrets(&ListSecretsRequest{
					PageNo:   i(1),
					PageSize: i(1),
					Filters: []*SecretFilter{{
						KeywordType: s("SecretType"),
						Keyword:     []*string{s("Generic")},
					}},
				})
			},
		},
		{
			action: "CreateSecret", path: "/ssm",
			body:  `{"SecreteName":"/kms/general/test","SecretType":"Generic","SecretData":"demo","RotateEnable":false}`,
			reply: `{"Success":true,"SecretId":"s"}`,
			call: func(c *Client) (interface{}, error) {
				return c.CreateSecret(&CreateSecretRequest{
					SecreteName:  s("/kms/general/test"),
					SecretType:   s("Generic"),
					SecretData:   s("demo"),
					RotateEnable: util.PtrBool(false),
				})
			},
		},
		{
			action: "GetSecretInfo", path: "/ssm",
			body:  `{"SecretId":"s"}`,
			reply: `{"SecretId":"s","SecretName":"/kms/general/test","GenericSecretList":[{"version":"v1","status":"Current"}]}`,
			call: func(c *Client) (interface{}, error) {
				return c.GetSecretInfo(&GetSecretInfoRequest{SecretId: s("s")})
			},
		},
		{
			action: "GetSecretValue", path: "/ssm",
			body:  `{"SecretId":"s","SecretVersion":"v1"}`,
			reply: `{"SecretId":"s","SecretVersion":"v1","SecretGenericData":"demo"}`,
			call: func(c *Client) (interface{}, error) {
				return c.GetSecretValue(&GetSecretValueRequest{SecretId: s("s"), SecretVersion: s("v1")})
			},
		},
		{
			action: "PutSecretValue", path: "/ssm",
			body:  `{"SecretId":"s","SecretVersion":"v2","SecretData":"demo"}`,
			reply: `{"Success":true,"SecretId":"s"}`,
			call: func(c *Client) (interface{}, error) {
				return c.PutSecretValue(&PutSecretValueRequest{
					SecretId:      s("s"),
					SecretVersion: s("v2"),
					SecretData:    s("demo"),
				})
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.action, func(t *testing.T) {
			var wantBody map[string]interface{}
			if err := json.Unmarshal([]byte(tc.body), &wantBody); err != nil {
				t.Fatal(err)
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != tc.path || r.URL.RawQuery != "action="+tc.action {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
				}
				var body map[string]interface{}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode request: %v", err)
				} else if !reflect.DeepEqual(body, wantBody) {
					t.Errorf("request body = %v, want %v", body, wantBody)
				}
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("x-bce-request-id", "test-request")
				io.WriteString(w, tc.reply)
			}))
			defer server.Close()
			c, err := NewClient("test-ak", "test-sk", server.URL)
			if err != nil {
				t.Fatal(err)
			}
			result, err := tc.call(c)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.action, err)
			}
			if tc.reply == "" {
				if result != nil {
					t.Errorf("unexpected result: %v", result)
				}
				return
			}
			data, err := json.Marshal(result)
			if err != nil {
				t.Fatal(err)
			}
			var got, want map[string]interface{}
			if err = json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if err = json.Unmarshal([]byte(tc.reply), &want); err != nil {
				t.Fatal(err)
			}
			delete(got, "metadata")
			if !reflect.DeepEqual(got, want) {
				t.Errorf("response fields = %v, want %v", got, want)
			}
		})
	}
}

func TestClientErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("action") == "ListSecrets" {
			io.WriteString(w, `{"pageNumber":`)
			return
		}
		w.Header().Set("x-bce-request-id", "test-request")
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"code":"IllegalParameter","message":"invalid key ID"}`)
	}))
	defer server.Close()
	c, err := NewClient("test-ak", "test-sk", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	result, err := c.DescribeKey(&DescribeKeyRequest{KeyId: util.PtrString("unknown")})
	var serviceErr *bce.BceServiceError
	if result != nil || !errors.As(err, &serviceErr) || serviceErr.StatusCode != 400 || serviceErr.Code != "IllegalParameter" || serviceErr.RequestId != "test-request" {
		t.Errorf("DescribeKey returned %v, %v", result, err)
	}
	if response, err := c.ListSecrets(&ListSecretsRequest{}); err == nil || response != nil {
		t.Errorf("ListSecrets accepted malformed JSON: %v, %v", response, err)
	}
}

func TestGetSecretValueBCC(t *testing.T) {
	for _, body := range []string{
		`{"SecretBccData":{"UserName":"example"}}`,
		`{"SecretBccData":[{"UserName":"example"}]}`,
	} {
		var result GetSecretValueResponse
		if err := json.Unmarshal([]byte(body), &result); err != nil {
			t.Fatal(err)
		}
		if len(result.SecretBccData) != 1 || result.SecretBccData[0] == nil || util.StringValue(result.SecretBccData[0].UserName) != "example" {
			t.Errorf("failed to decode BCC secret from %s", body)
		}
	}
}

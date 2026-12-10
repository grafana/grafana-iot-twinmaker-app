package schema_test

import (
	_ "embed"
	"testing"

	"github.com/grafana/dsconfig/schema"
	"github.com/grafana/grafana-aws-sdk/pkg/awsds"
	sdkSchema "github.com/grafana/grafana-plugin-sdk-go/experimental/pluginschema"
	"k8s.io/kube-openapi/pkg/spec3"
)

//go:embed dsconfig.json
var configSchemaJSON []byte

// twinMakerSettingsJSONModel represents the jsonData fields accepted and used by
// the AWS IoT TwinMaker datasource at runtime. It mirrors the active fields of
// models.TwinMakerDataSourceSetting while:
//   - using the frontend/schema camelCase tag `assumeRoleArn` instead of the
//     upstream awsds struct tag `assumeRoleARN` (both unmarshal identically at
//     runtime via encoding/json case-insensitive matching);
//   - omitting unused embedded awsds fields (HTTP proxy fields proxyType,
//     proxyUrl, proxyUsername; Grafana Assume Role fields grafanaExternalId,
//     usePerDatasourceExternalId) and the overwritten `uid` field;
//   - including Grafana SDK Secure Socks Proxy (PDC) fields read via
//     ProxyOptionsFromContext.
type twinMakerSettingsJSONModel struct {
	Profile                  string         `json:"profile"`
	Region                   string         `json:"region"`
	AuthType                 awsds.AuthType `json:"authType"`
	AssumeRoleARN            string         `json:"assumeRoleArn"`
	ExternalID               string         `json:"externalId"`
	Endpoint                 string         `json:"endpoint"`
	DefaultRegion            string         `json:"defaultRegion"`
	AssumeRoleARNWriter      string         `json:"assumeRoleArnWriter"`
	WorkspaceID              string         `json:"workspaceId"`
	EnableSecureSocksProxy   bool           `json:"enableSecureSocksProxy,omitempty"`
	SecureSocksProxyUsername string         `json:"secureSocksProxyUsername,omitempty"`
}

var settingsExamples = &sdkSchema.SettingsExamples{
	Examples: map[string]*spec3.Example{
		"aws-sdk-default": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "AWS SDK Default with Assume Role",
				Description: "Connect to an AWS IoT TwinMaker workspace using the default AWS credential chain and a required workspace-scoped IAM role.",
				Value: map[string]any{
					"apiVersion": "datasource.grafana.app/v0alpha1",
					"kind":       "DataSource",
					"metadata": map[string]any{
						"name": "twinmaker-default",
					},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"authType":      "default",
							"defaultRegion": "us-east-1",
							"assumeRoleArn": "arn:aws:iam::123456789012:role/TwinMakerDashboardRole",
							"workspaceId":   "CookieFactory",
						},
					},
				},
			},
		},
		"access-and-secret-key-with-writer": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "Access and Secret Key with Writer Role",
				Description: "Authenticate with static AWS access keys, assume a read role for workspace queries, and configure an optional writer role for alarm threshold updates.",
				Value: map[string]any{
					"apiVersion": "datasource.grafana.app/v0alpha1",
					"kind":       "DataSource",
					"metadata": map[string]any{
						"name": "twinmaker-keys-writer",
					},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"authType":            "keys",
							"defaultRegion":       "us-west-2",
							"assumeRoleArn":       "arn:aws:iam::123456789012:role/TwinMakerReadRole",
							"assumeRoleArnWriter": "arn:aws:iam::123456789012:role/TwinMakerWriteRole",
							"workspaceId":         "FactoryFloor01",
						},
					},
					"secure": map[string]any{
						"accessKey": map[string]any{
							"create": "YOUR_AWS_ACCESS_KEY_ID",
						},
						"secretKey": map[string]any{
							"create": "YOUR_AWS_SECRET_ACCESS_KEY",
						},
					},
				},
			},
		},
		"credentials-file-with-pdc": {
			ExampleProps: spec3.ExampleProps{
				Summary:     "Credentials File with PDC",
				Description: "Use a named AWS credentials profile with Grafana Private Data source Connect (Secure Socks Proxy).",
				Value: map[string]any{
					"apiVersion": "datasource.grafana.app/v0alpha1",
					"kind":       "DataSource",
					"metadata": map[string]any{
						"name": "twinmaker-creds-pdc",
					},
					"spec": map[string]any{
						"jsonData": map[string]any{
							"authType":               "credentials",
							"profile":                "twinmaker-prod",
							"defaultRegion":          "eu-west-1",
							"assumeRoleArn":          "arn:aws:iam::123456789012:role/TwinMakerDashboardRole",
							"workspaceId":            "PlantEU01",
							"enableSecureSocksProxy": true,
						},
					},
				},
			},
		},
	},
}

//go:generate go test -run TestPlugin -args -generateArtifacts
func TestPlugin(t *testing.T) {
	schema.RunPluginTests(t, schema.PluginUnderTest{
		ID:                "grafana-iot-twinmaker-datasource",
		ConfigSchemaJSON:  configSchemaJSON,
		SettingsJSONModel: twinMakerSettingsJSONModel{},
		SecureKeys:        []string{"accessKey", "secretKey"},
		SettingsExamples:  settingsExamples,
	})
}

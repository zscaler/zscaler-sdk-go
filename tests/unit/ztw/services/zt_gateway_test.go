// Package services provides unit tests for ZTW services
package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zscaler/zscaler-sdk-go/v3/tests/unit/common"
	ztgateway "github.com/zscaler/zscaler-sdk-go/v3/zscaler/ztw/services/zt_gateway"
)

// The ZT Gateway API's request and response bodies are a oneOf on platform: AWS and GCP
// share most fields and each has its own. The SDK models both variants with one struct,
// so these tests decode a response of each variant with every documented field and check
// that nothing is dropped.

const ztGatewayLocationTemplateResponse = `{
	"id": 42,
	"name": "Default Location Template",
	"desc": "default",
	"editable": true,
	"lastModTime": 1765000000,
	"lastModUid": {
		"id": 9001,
		"name": "admin",
		"isNameL10nTag": false,
		"extensions": {"key": "value"},
		"deleted": false,
		"externalId": "ext-1",
		"associationTime": 1765000001
	},
	"template": {
		"templatePrefix": "ztgw",
		"xffForwardEnabled": true,
		"authRequired": true,
		"cautionEnabled": true,
		"aupEnabled": true,
		"aupTimeoutInDays": 7,
		"ofwEnabled": true,
		"ipsControl": true,
		"enforceBandwidthControl": true,
		"upBandwidth": 10,
		"dnBandwidth": 20,
		"displayTimeUnit": "HOUR",
		"idleTimeInMinutes": 30,
		"surrogateIPEnforcedForKnownBrowsers": true,
		"surrogateRefreshTimeUnit": "MINUTE",
		"surrogateRefreshTimeInMinutes": 15,
		"surrogateIP": true
	}
}`

const ztGatewayAwsResponse = `{
	"id": 101,
	"name": "aws-gw",
	"platform": "AWS",
	"region": "us-east-1",
	"availabilityZoneIds": ["use1-az1", "use1-az2"],
	"createTime": 1765000000,
	"lastModTime": 1765000100,
	"lastModUid": {"id": 7, "name": "admin", "deleted": false},
	"healthStatus": "HEALTHY",
	"egressIPs": {"use1-az1": "203.0.113.10"},
	"endpointServiceName": "com.amazonaws.vpce.us-east-1.vpce-svc-0123",
	"endpoints": [{"id": "vpce-1"}],
	"endpointsCount": "1",
	"provData": {
		"accountGroups": [{"id": 11, "name": "group", "deleted": false}],
		"additionalAwsAccounts": ["644370868001"],
		"allowedAccounts": [{"id": 12, "name": "account", "deleted": false}],
		"drTestingMode": true,
		"globalProfile": {"id": 13, "name": "global", "deleted": false},
		"locationName": "aws-gw-location",
		"locationTemplate": ` + ztGatewayLocationTemplateResponse + `
	}
}`

const ztGatewayGcpResponse = `{
	"id": 202,
	"name": "gcp-gw",
	"platform": "GCP",
	"region": "us-central1",
	"availabilityZoneIds": ["us-central1-a"],
	"createTime": 1765000000,
	"lastModTime": 1765000100,
	"lastModUid": {"id": 7, "name": "admin", "deleted": false},
	"healthStatus": "HEALTHY",
	"egressIPs": {"us-central1-a": "203.0.113.20"},
	"interceptDeploymentGroup": "projects/p/locations/global/interceptDeploymentGroups/g",
	"interceptEndpointGroups": [{"name": "eg-1"}],
	"interceptEndpointGroupsCount": "1",
	"provData": {
		"drTestingMode": true,
		"globalProfile": {"id": 13, "name": "global", "deleted": false},
		"iamPrincipals": [
			{"addedOn": 1765000000123, "type": "SERVICE_ACCOUNT", "value": "sa@p.iam.gserviceaccount.com"},
			{"addedOn": 1765000000456, "type": "GROUP", "value": "group@example.com"}
		],
		"locationName": "gcp-gw-location",
		"locationTemplate": ` + ztGatewayLocationTemplateResponse + `
	}
}`

func assertZtGatewayLocationTemplate(t *testing.T, lt *ztgateway.LocationTemplate) {
	t.Helper()
	require.NotNil(t, lt)
	assert.Equal(t, 42, lt.ID)
	assert.Equal(t, "Default Location Template", lt.Name)
	assert.Equal(t, "default", lt.Desc)
	assert.True(t, lt.Editable)
	assert.Equal(t, 1765000000, lt.LastModTime)

	require.NotNil(t, lt.LastModUid)
	assert.Equal(t, 9001, lt.LastModUid.ID)
	assert.Equal(t, "admin", lt.LastModUid.Name)
	assert.Equal(t, "value", lt.LastModUid.Extensions["key"])
	assert.Equal(t, "ext-1", lt.LastModUid.ExternalID)
	assert.Equal(t, 1765000001, lt.LastModUid.AssociationTime)

	tpl := lt.Template
	require.NotNil(t, tpl)
	assert.Equal(t, "ztgw", tpl.TemplatePrefix)
	assert.True(t, tpl.XffForwardEnabled)
	assert.True(t, tpl.AuthRequired)
	assert.True(t, tpl.CautionEnabled)
	assert.True(t, tpl.AupEnabled)
	assert.Equal(t, 7, tpl.AupTimeoutInDays)
	assert.True(t, tpl.OfwEnabled)
	assert.True(t, tpl.IpsControl)
	assert.True(t, tpl.EnforceBandwidthControl)
	assert.Equal(t, 10, tpl.UpBandwidth)
	assert.Equal(t, 20, tpl.DnBandwidth)
	assert.Equal(t, "HOUR", tpl.DisplayTimeUnit)
	assert.Equal(t, 30, tpl.IdleTimeInMinutes)
	assert.True(t, tpl.SurrogateIPEnforcedForKnownBrowsers)
	assert.Equal(t, "MINUTE", tpl.SurrogateRefreshTimeUnit)
	assert.Equal(t, 15, tpl.SurrogateRefreshTimeInMinutes)
	assert.True(t, tpl.SurrogateIP)
}

func assertZtGatewayCommon(t *testing.T, gw *ztgateway.ZtGateway) {
	t.Helper()
	assert.Equal(t, 1765000000, gw.CreateTime)
	assert.Equal(t, 1765000100, gw.LastModTime)
	require.NotNil(t, gw.LastModUid)
	assert.Equal(t, 7, gw.LastModUid.ID)
	assert.Equal(t, "admin", gw.LastModUid.Name)
	assert.Equal(t, "HEALTHY", gw.HealthStatus)
	require.NotNil(t, gw.ProvData)
	assert.True(t, gw.ProvData.DrTestingMode)
	require.NotNil(t, gw.ProvData.GlobalProfile)
	assert.Equal(t, 13, gw.ProvData.GlobalProfile.ID)
	assert.Equal(t, "global", gw.ProvData.GlobalProfile.Name)
	assertZtGatewayLocationTemplate(t, gw.ProvData.LocationTemplate)
}

func TestZtGateway_AwsResponse_AllFields(t *testing.T) {
	var gw ztgateway.ZtGateway
	require.NoError(t, json.Unmarshal([]byte(ztGatewayAwsResponse), &gw))

	assert.Equal(t, 101, gw.ID)
	assert.Equal(t, "aws-gw", gw.Name)
	assert.Equal(t, "AWS", gw.Platform)
	assert.Equal(t, "us-east-1", gw.Region)
	assert.Equal(t, []string{"use1-az1", "use1-az2"}, gw.AvailabilityZoneIds)
	assert.Equal(t, "203.0.113.10", gw.EgressIPs["use1-az1"])
	assert.Equal(t, "com.amazonaws.vpce.us-east-1.vpce-svc-0123", gw.EndpointServiceName)
	require.Len(t, gw.Endpoints, 1)
	assert.Equal(t, "vpce-1", gw.Endpoints[0]["id"])
	assert.Equal(t, "1", gw.EndpointsCount)
	assertZtGatewayCommon(t, &gw)

	pd := gw.ProvData
	require.Len(t, pd.AccountGroups, 1)
	assert.Equal(t, 11, pd.AccountGroups[0].ID)
	assert.Equal(t, "group", pd.AccountGroups[0].Name)
	assert.Equal(t, []string{"644370868001"}, pd.AdditionalAwsAccounts)
	require.Len(t, pd.AllowedAccounts, 1)
	assert.Equal(t, 12, pd.AllowedAccounts[0].ID)
	assert.Equal(t, "account", pd.AllowedAccounts[0].Name)
	assert.Equal(t, "aws-gw-location", pd.LocationName)
	assert.Empty(t, pd.IamPrincipals)
}

func TestZtGateway_GcpResponse_AllFields(t *testing.T) {
	var gw ztgateway.ZtGateway
	require.NoError(t, json.Unmarshal([]byte(ztGatewayGcpResponse), &gw))

	assert.Equal(t, 202, gw.ID)
	assert.Equal(t, "gcp-gw", gw.Name)
	assert.Equal(t, "GCP", gw.Platform)
	assert.Equal(t, "us-central1", gw.Region)
	assert.Equal(t, []string{"us-central1-a"}, gw.AvailabilityZoneIds)
	assert.Equal(t, "203.0.113.20", gw.EgressIPs["us-central1-a"])
	assert.Equal(t, "projects/p/locations/global/interceptDeploymentGroups/g", gw.InterceptDeploymentGroup)
	require.Len(t, gw.InterceptEndpointGroups, 1)
	assert.Equal(t, "eg-1", gw.InterceptEndpointGroups[0]["name"])
	assert.Equal(t, "1", gw.InterceptEndpointGroupsCount)
	assertZtGatewayCommon(t, &gw)

	pd := gw.ProvData
	assert.Equal(t, "gcp-gw-location", pd.LocationName)
	require.Len(t, pd.IamPrincipals, 2)
	assert.Equal(t, ztgateway.IamPrincipal{AddedOn: 1765000000123, Type: "SERVICE_ACCOUNT", Value: "sa@p.iam.gserviceaccount.com"}, pd.IamPrincipals[0])
	assert.Equal(t, ztgateway.IamPrincipal{AddedOn: 1765000000456, Type: "GROUP", Value: "group@example.com"}, pd.IamPrincipals[1])
	assert.Empty(t, pd.AccountGroups)
	assert.Empty(t, pd.AllowedAccounts)
	assert.Empty(t, pd.AdditionalAwsAccounts)
}

// TestZtGateway_GcpRequest checks the body sent for a GCP gateway: only the GCP and shared
// provData fields, with the location template's documented request fields.
func TestZtGateway_GcpRequest(t *testing.T) {
	body := ztgateway.ZtGateway{
		Name:                "gcp-gw",
		Platform:            "GCP",
		Region:              "us-central1",
		AvailabilityZoneIds: []string{"us-central1-a"},
		ProvData: &ztgateway.ProvData{
			LocationTemplate: &ztgateway.LocationTemplate{ID: 42, Name: "Default Location Template", Deleted: true},
			GlobalProfile:    &ztgateway.GlobalProfile{ID: 13},
			LocationName:     "gcp-gw-location",
			DrTestingMode:    true,
			IamPrincipals:    []ztgateway.IamPrincipal{{Type: "USER", Value: "user@example.com"}},
		},
	}

	got, err := json.Marshal(body)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"name": "gcp-gw",
		"platform": "GCP",
		"region": "us-central1",
		"availabilityZoneIds": ["us-central1-a"],
		"provData": {
			"locationTemplate": {"id": 42, "name": "Default Location Template", "deleted": true},
			"globalProfile": {"id": 13},
			"locationName": "gcp-gw-location",
			"drTestingMode": true,
			"iamPrincipals": [{"type": "USER", "value": "user@example.com"}]
		}
	}`, string(got))
}

func TestZtGateway_Get_GcpGateway_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	server.On("GET", "/ztw/api/v1/ztGateway/202", common.SuccessResponse(json.RawMessage(ztGatewayGcpResponse)))

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	gw, err := ztgateway.Get(context.Background(), service, 202)
	require.NoError(t, err)
	require.NotNil(t, gw)
	assert.Equal(t, "GCP", gw.Platform)
	assert.Equal(t, "projects/p/locations/global/interceptDeploymentGroups/g", gw.InterceptDeploymentGroup)
	require.NotNil(t, gw.ProvData)
	require.Len(t, gw.ProvData.IamPrincipals, 2)
	assert.Equal(t, "SERVICE_ACCOUNT", gw.ProvData.IamPrincipals[0].Type)
	assertZtGatewayLocationTemplate(t, gw.ProvData.LocationTemplate)
}

// Package unit provides unit tests for ZPA services
package unit

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zscaler/zscaler-sdk-go/v3/tests/unit/common"
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/zpa/services/cloudbrowserisolation/cbiprofilecontroller"
)

func TestCBIProfileController_Get_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	profileID := "profile-12345"
	// Correct path: /zpa/cbiconfig/cbi/api/customers/{customerId}/profiles/{id} (plural)
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles/" + profileID

	server.On("GET", path, common.SuccessResponse(cbiprofilecontroller.IsolationProfile{
		ID:   profileID,
		Name: "Test Profile",
	}))

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	result, _, err := cbiprofilecontroller.Get(context.Background(), service, profileID)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, profileID, result.ID)
}

func TestCBIProfileController_GetAll_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	// Correct path: /zpa/cbiconfig/cbi/api/customers/{customerId}/profiles (plural)
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles"

	server.On("GET", path, common.SuccessResponse([]cbiprofilecontroller.IsolationProfile{{ID: "profile-001"}, {ID: "profile-002"}}))

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	result, _, err := cbiprofilecontroller.GetAll(context.Background(), service)

	require.NoError(t, err)
	assert.Len(t, result, 2)
}

func TestCBIProfileController_Create_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	// CBI profile Create hits the same plural endpoint as List:
	// /zpa/cbiconfig/cbi/api/customers/{customerId}/profiles
	// (see cbiProfileEndpoint = "/profiles" in cbiprofilecontroller.go).
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles"

	server.On("POST", path, common.SuccessResponse(cbiprofilecontroller.IsolationProfile{
		ID:   "new-profile-123",
		Name: "New Profile",
	}))

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	newProfile := &cbiprofilecontroller.IsolationProfile{
		Name: "New Profile",
	}

	result, _, err := cbiprofilecontroller.Create(context.Background(), service, newProfile)

	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "new-profile-123", result.ID)
}

func TestCBIProfileController_Update_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	profileID := "profile-12345"
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles/" + profileID

	server.On("PUT", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	updateProfile := &cbiprofilecontroller.IsolationProfile{
		ID:   profileID,
		Name: "Updated Profile",
	}

	resp, err := cbiprofilecontroller.Update(context.Background(), service, profileID, updateProfile)

	require.NoError(t, err)
	require.NotNil(t, resp)
}

func TestCBIProfileController_Delete_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	profileID := "profile-12345"
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles/" + profileID

	server.On("DELETE", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	resp, err := cbiprofilecontroller.Delete(context.Background(), service, profileID)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestCBIProfileController_GetByNameOrID_ByID_SDK(t *testing.T) {
	api := common.NewZPATest(t)
	cbiProfiles := "/zpa/cbiconfig/cbi/api/customers/" + api.CustomerID + "/profiles"
	profileID := "profile-xyz"
	api.On("GET", cbiProfiles,
		common.SuccessResponse([]cbiprofilecontroller.IsolationProfile{{ID: profileID, Name: "Listed Name"}}))
	api.On("GET", cbiProfiles+"/"+profileID, common.SuccessResponse(cbiprofilecontroller.IsolationProfile{
		ID: profileID, Name: "Fetched Name",
	}))

	got, _, err := cbiprofilecontroller.GetByNameOrID(context.Background(), api.Service, profileID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, profileID, got.ID)
	assert.Equal(t, "Fetched Name", got.Name)
}

func TestCBIProfileController_GetByNameOrID_ByName_SDK(t *testing.T) {
	api := common.NewZPATest(t)
	cbiProfiles := "/zpa/cbiconfig/cbi/api/customers/" + api.CustomerID + "/profiles"
	wantName := "CI Profile Gamma"
	profileID := "profile-by-name"
	api.On("GET", cbiProfiles,
		common.SuccessResponse([]cbiprofilecontroller.IsolationProfile{{ID: profileID, Name: wantName}}))
	api.On("GET", cbiProfiles+"/"+profileID, common.SuccessResponse(cbiprofilecontroller.IsolationProfile{
		ID: profileID, Name: wantName,
	}))

	got, _, err := cbiprofilecontroller.GetByNameOrID(context.Background(), api.Service, wantName)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, profileID, got.ID)
}

func TestCBIProfileController_GetByNameOrID_NotFound_SDK(t *testing.T) {
	api := common.NewZPATest(t)
	cbiProfiles := "/zpa/cbiconfig/cbi/api/customers/" + api.CustomerID + "/profiles"
	api.On("GET", cbiProfiles, common.SuccessResponse([]cbiprofilecontroller.IsolationProfile{
		{ID: "other", Name: "Other"},
	}))

	got, _, err := cbiprofilecontroller.GetByNameOrID(context.Background(), api.Service, "does-not-exist")
	require.Error(t, err)
	require.Nil(t, got)
	assert.Contains(t, err.Error(), "does-not-exist")
}

// The update request always carries deepLink.enabled and deepLink.applications.
// The API rejects a deepLink object without "enabled", and an update that leaves
// deepLink out keeps the current setting, so enabled=false must be sent to turn
// deep linking off.
func TestCBIProfileController_Update_DeepLink_SDK(t *testing.T) {
	cases := []struct {
		name     string
		deepLink *cbiprofilecontroller.DeepLink
		want     map[string]interface{}
	}{
		{
			name:     "disabled is sent explicitly",
			deepLink: &cbiprofilecontroller.DeepLink{},
			want:     map[string]interface{}{"enabled": false, "applications": []interface{}{}},
		},
		{
			name:     "enabled with applications",
			deepLink: &cbiprofilecontroller.DeepLink{Enabled: true, Applications: []string{"app1", "app2"}},
			want:     map[string]interface{}{"enabled": true, "applications": []interface{}{"app1", "app2"}},
		},
		{
			name:     "nil applications are sent as an empty list",
			deepLink: &cbiprofilecontroller.DeepLink{Enabled: true},
			want:     map[string]interface{}{"enabled": true, "applications": []interface{}{}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := common.NewTestServer()
			defer server.Close()

			profileID := "profile-12345"
			path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles/" + profileID
			server.On("PUT", path, common.NoContentResponse())

			service, err := common.CreateTestService(context.Background(), server, testCustomerID)
			require.NoError(t, err)

			profile := &cbiprofilecontroller.IsolationProfile{
				ID:               profileID,
				Name:             "Updated Profile",
				SecurityControls: &cbiprofilecontroller.SecurityControls{DeepLink: tc.deepLink},
			}
			_, err = cbiprofilecontroller.Update(context.Background(), service, profileID, profile)
			require.NoError(t, err)

			req := server.LastRequest()
			require.NotNil(t, req)
			var body map[string]interface{}
			require.NoError(t, json.Unmarshal(req.Body, &body))
			controls, ok := body["securityControls"].(map[string]interface{})
			require.True(t, ok, "request has no securityControls: %s", req.Body)
			assert.Equal(t, tc.want, controls["deepLink"])
		})
	}
}

// Without a deepLink, the update request leaves deepLink out.
func TestCBIProfileController_Update_NoDeepLink_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	profileID := "profile-12345"
	path := "/zpa/cbiconfig/cbi/api/customers/" + testCustomerID + "/profiles/" + profileID
	server.On("PUT", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, testCustomerID)
	require.NoError(t, err)

	profile := &cbiprofilecontroller.IsolationProfile{
		ID:               profileID,
		Name:             "Updated Profile",
		SecurityControls: &cbiprofilecontroller.SecurityControls{CopyPaste: "all"},
	}
	_, err = cbiprofilecontroller.Update(context.Background(), service, profileID, profile)
	require.NoError(t, err)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(server.LastRequest().Body, &body))
	controls := body["securityControls"].(map[string]interface{})
	assert.NotContains(t, controls, "deepLink")
}

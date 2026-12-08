// Package services provides unit tests for ZIA services
package services

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zscaler/zscaler-sdk-go/v3/tests/unit/common"
	"github.com/zscaler/zscaler-sdk-go/v3/zscaler/zia/services/adminauditlogs"
)

// =====================================================
// SDK Function Tests
// =====================================================

func TestAdminAuditLogs_GetAll_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"

	server.On("GET", path, common.SuccessResponse(adminauditlogs.AuditLogEntryReportTaskInfo{
		Status:                "COMPLETE",
		ProgressItemsComplete: 1000,
		ProgressEndTime:       1699999999,
	}))

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	result, err := adminauditlogs.GetAll(context.Background(), service)

	require.NoError(t, err)
	assert.Equal(t, "COMPLETE", result.Status)
	assert.Equal(t, 1000, result.ProgressItemsComplete)
}

func TestAdminAuditLogs_CreateAdminAuditLogsExport_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"

	server.On("POST", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	exportRequest := adminauditlogs.AuditLogEntryRequest{
		StartTime: 1699000000,
		EndTime:   1699999999,
	}

	resp, err := adminauditlogs.CreateAdminAuditLogsExport(context.Background(), service, exportRequest)

	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestAdminAuditLogs_Delete_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"

	server.On("DELETE", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.Delete(context.Background(), service)

	require.NoError(t, err)
}

// GetAdminAuditLogsDownload returns the report body verbatim: the endpoint
// answers with CSV, so the raw bytes must survive untouched.

func TestAdminAuditLogs_GetAdminAuditLogsDownload_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport/download"
	csvPayload := "Recorded Time,Admin Login ID,Action\n2026-01-01 00:00:00,admin,CREATE\n"

	server.On("GET", path, common.CSVResponse(csvPayload))

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	result, err := adminauditlogs.GetAdminAuditLogsDownload(context.Background(), service)
	require.NoError(t, err)
	assert.Equal(t, csvPayload, string(result))
}

func TestAdminAuditLogs_GetAdminAuditLogsDownload_Error_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport/download"
	server.On("GET", path, common.NotFoundResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	result, err := adminauditlogs.GetAdminAuditLogsDownload(context.Background(), service)
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestAdminAuditLogs_CreateAdminAuditLogsExport_OKWithBody_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	// The API answers a started export with 200 and an EXECUTING body rather
	// than 204. That used to be rejected as "unexpected response code: 200".
	server.On("POST", path, common.SuccessResponse(adminauditlogs.AuditLogEntryReportTaskInfo{
		Status:     "EXECUTING",
		StatusId:   "7e3a108d-0000-0000-0000-000000000000",
		ReportType: "ZMANAGE_AUDIT_LOG_ENTRY_REPORT",
	}))

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	resp, err := adminauditlogs.CreateAdminAuditLogsExport(context.Background(), service, adminauditlogs.AuditLogEntryRequest{
		StartTime: 1699000000,
		EndTime:   1699999999,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.Equal(t, 200, resp.StatusCode)
}

func TestAdminAuditLogs_CreateAdminAuditLogsExport_Error_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	server.On("POST", path, common.NotFoundResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.CreateAdminAuditLogsExport(context.Background(), service, adminauditlogs.AuditLogEntryRequest{
		StartTime: 1699000000,
		EndTime:   1699999999,
	})
	require.Error(t, err)
}

func TestAdminAuditLogs_GetAll_NotFound_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	server.On("GET", path, common.NotFoundResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.GetAll(context.Background(), service)
	require.Error(t, err)
}

func TestAdminAuditLogs_GetAll_DeterministicServerError_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	// A 500 whose body carries a non-empty string `code` is a permanent API
	// verdict, not a transient fault, so it must surface immediately instead
	// of burning the retry budget (errorx.IsRetryableServerError).
	server.On("GET", path, common.MockResponse{
		StatusCode: http.StatusInternalServerError,
		Body:       `{"code":"UNEXPECTED_ERROR","message":"Invalid url category"}`,
	})

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	start := time.Now()
	_, err = adminauditlogs.GetAll(context.Background(), service)
	require.Error(t, err)
	assert.Equal(t, 1, server.GetCallCount("GET", path), "a deterministic 500 must not be retried")
	assert.Less(t, time.Since(start), 10*time.Second, "a deterministic 500 must not back off")
}

func TestAdminAuditLogs_CreateAdminAuditLogsExport_Payload_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	server.On("POST", path, common.NoContentResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.CreateAdminAuditLogsExport(context.Background(), service, adminauditlogs.AuditLogEntryRequest{
		StartTime:   1699000000,
		EndTime:     1699999999,
		ActionTypes: []string{"CREATE"},
		Category:    "FIREWALL",
	})
	require.NoError(t, err)

	// The export request must reach the bare endpoint with the time range in
	// the body. A path that carries anything beyond the endpoint itself (the
	// defect reported against the Python SDK) would not match this.
	var export *common.RecordedRequest
	for i := range server.Handler.Requests {
		if server.Handler.Requests[i].Method == "POST" && server.Handler.Requests[i].Path == path {
			export = &server.Handler.Requests[i]
		}
	}
	require.NotNil(t, export, "no POST recorded against %s", path)
	assert.Equal(t, path, export.Path)

	var sent map[string]interface{}
	require.NoError(t, json.Unmarshal(export.Body, &sent))
	assert.Equal(t, float64(1699000000), sent["startTime"])
	assert.Equal(t, float64(1699999999), sent["endTime"])
	assert.Equal(t, "FIREWALL", sent["category"])
}

func TestAdminAuditLogs_GetAdminAuditLogsDownload_RequestsJSONContentType_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport/download"
	server.On("GET", path, common.CSVResponse("a,b\n1,2\n"))

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.GetAdminAuditLogsDownload(context.Background(), service)
	require.NoError(t, err)

	// ReadRaw is called with an empty request content type on purpose: the
	// download is a body-less GET, and asking for text/csv can be rejected by
	// the OneAPI gateway with 415. Guard that it stays application/json.
	var download *common.RecordedRequest
	for i := range server.Handler.Requests {
		if server.Handler.Requests[i].Path == path {
			download = &server.Handler.Requests[i]
		}
	}
	require.NotNil(t, download, "no GET recorded against %s", path)
	assert.Equal(t, "application/json", download.Headers.Get("Content-Type"))
}

func TestAdminAuditLogs_Delete_Error_SDK(t *testing.T) {
	server := common.NewTestServer()
	defer server.Close()

	path := "/zia/api/v1/auditlogEntryReport"
	server.On("DELETE", path, common.NotFoundResponse())

	service, err := common.CreateTestService(context.Background(), server, "123456")
	require.NoError(t, err)

	_, err = adminauditlogs.Delete(context.Background(), service)
	require.Error(t, err)
}

// =====================================================
// Structure Tests
// =====================================================

func TestAdminAuditLogs_Structure(t *testing.T) {
	t.Parallel()

	t.Run("AuditLogEntryReportTaskInfo JSON marshaling", func(t *testing.T) {
		taskInfo := adminauditlogs.AuditLogEntryReportTaskInfo{
			Status:                "COMPLETE",
			ProgressItemsComplete: 1000,
			ProgressEndTime:       1699999999,
			ErrorMessage:          "",
			ErrorCode:             "",
		}

		data, err := json.Marshal(taskInfo)
		require.NoError(t, err)

		assert.Contains(t, string(data), `"status":"COMPLETE"`)
		assert.Contains(t, string(data), `"progressItemsComplete":1000`)
	})

	t.Run("AuditLogEntryReportTaskInfo JSON unmarshaling", func(t *testing.T) {
		jsonData := `{
			"status": "IN_PROGRESS",
			"progressItemsComplete": 500,
			"progressEndTime": 0,
			"errorMessage": "",
			"errorCode": ""
		}`

		var taskInfo adminauditlogs.AuditLogEntryReportTaskInfo
		err := json.Unmarshal([]byte(jsonData), &taskInfo)
		require.NoError(t, err)

		assert.Equal(t, "IN_PROGRESS", taskInfo.Status)
		assert.Equal(t, 500, taskInfo.ProgressItemsComplete)
	})

	t.Run("AuditLogEntryReportTaskInfo carries statusId and reportType", func(t *testing.T) {
		// POST /auditlogEntryReport answers a started export with this body;
		// the identifier used to be dropped because the struct had no field.
		jsonData := `{
			"status": "EXECUTING",
			"statusId": "7e3a108d-0000-0000-0000-000000000000",
			"reportType": "ZMANAGE_AUDIT_LOG_ENTRY_REPORT"
		}`

		var taskInfo adminauditlogs.AuditLogEntryReportTaskInfo
		err := json.Unmarshal([]byte(jsonData), &taskInfo)
		require.NoError(t, err)

		assert.Equal(t, "EXECUTING", taskInfo.Status)
		assert.Equal(t, "7e3a108d-0000-0000-0000-000000000000", taskInfo.StatusId)
		assert.Equal(t, "ZMANAGE_AUDIT_LOG_ENTRY_REPORT", taskInfo.ReportType)

		data, err := json.Marshal(taskInfo)
		require.NoError(t, err)
		assert.Contains(t, string(data), `"statusId":"7e3a108d-0000-0000-0000-000000000000"`)
		assert.Contains(t, string(data), `"reportType":"ZMANAGE_AUDIT_LOG_ENTRY_REPORT"`)
	})

	t.Run("AuditLogEntryReportTaskInfo with error", func(t *testing.T) {
		jsonData := `{
			"status": "ERROR",
			"progressItemsComplete": 0,
			"progressEndTime": 0,
			"errorMessage": "Failed to generate report",
			"errorCode": "REPORT_GENERATION_FAILED"
		}`

		var taskInfo adminauditlogs.AuditLogEntryReportTaskInfo
		err := json.Unmarshal([]byte(jsonData), &taskInfo)
		require.NoError(t, err)

		assert.Equal(t, "ERROR", taskInfo.Status)
		assert.Equal(t, "Failed to generate report", taskInfo.ErrorMessage)
		assert.Equal(t, "REPORT_GENERATION_FAILED", taskInfo.ErrorCode)
	})

	t.Run("AuditLogEntryRequest JSON marshaling", func(t *testing.T) {
		req := adminauditlogs.AuditLogEntryRequest{
			StartTime:       1699000000,
			EndTime:         1699999999,
			Page:            1,
			PageSize:        "100",
			AdminName:       "admin@company.com",
			ObjectName:      "Firewall Policy",
			ActionInterface: "UI",
			Category:        "FIREWALL",
			Subcategories:   []string{"RULE_CREATE", "RULE_UPDATE"},
			ActionResult:    "SUCCESS",
			ActionTypes:     []string{"CREATE", "UPDATE", "DELETE"},
		}

		data, err := json.Marshal(req)
		require.NoError(t, err)

		assert.Contains(t, string(data), `"startTime":1699000000`)
		assert.Contains(t, string(data), `"adminName":"admin@company.com"`)
		assert.Contains(t, string(data), `"category":"FIREWALL"`)
	})

	t.Run("AuditLogEntryRequest JSON unmarshaling", func(t *testing.T) {
		jsonData := `{
			"targetOrgId": 12345,
			"traceId": 67890,
			"startTime": 1699000000,
			"endTime": 1699999999,
			"page": 1,
			"pageSize": "50",
			"adminName": "security@company.com",
			"objectName": "URL Filtering",
			"actionInterface": "API",
			"category": "URL_FILTERING",
			"subcategories": ["RULE_CREATE"],
			"actionResult": "FAILURE",
			"actionTypes": ["CREATE"],
			"clientIP": 0
		}`

		var req adminauditlogs.AuditLogEntryRequest
		err := json.Unmarshal([]byte(jsonData), &req)
		require.NoError(t, err)

		assert.Equal(t, 12345, req.TargetOrgId)
		assert.Equal(t, "API", req.ActionInterface)
		assert.Equal(t, "FAILURE", req.ActionResult)
	})
}

func TestAdminAuditLogs_ResponseParsing(t *testing.T) {
	t.Parallel()

	t.Run("Parse completed task info", func(t *testing.T) {
		jsonResponse := `{
			"status": "COMPLETE",
			"progressItemsComplete": 5000,
			"progressEndTime": 1699999999
		}`

		var taskInfo adminauditlogs.AuditLogEntryReportTaskInfo
		err := json.Unmarshal([]byte(jsonResponse), &taskInfo)
		require.NoError(t, err)

		assert.Equal(t, "COMPLETE", taskInfo.Status)
		assert.Equal(t, 5000, taskInfo.ProgressItemsComplete)
	})
}

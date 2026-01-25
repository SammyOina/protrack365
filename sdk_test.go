package protrack365

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSDKMethods(t *testing.T) {
	// Setup mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		var response interface{}

		switch r.URL.Path {
		case "/api/device/mileage":
			response = MileageResponse{
				APIResponse: APIResponse{Code: 0, Message: "success"},
				Record: []MileageData{
					{IMEI: "1234567890", Mileage: 123.45},
				},
			}
		case "/api/message/send":
			response = APIResponse{Code: 0, Message: "success"}
		case "/api/user/list":
			response = UserListResponse{
				APIResponse: APIResponse{Code: 0, Message: "success"},
				Record: []UserInfo{
					{Account: "subuser1", Username: "Sub User 1"},
				},
			}
		case "/api/device/alertsettings/get":
			response = AlertSettingsResponse{
				APIResponse: APIResponse{Code: 0, Message: "success"},
				Record: []AlertSetting{
					{AlertType: 7, Threshold: "100", OnStatus: 1},
				},
			}
		case "/api/geofence/list":
			response = GeofenceListResponse{
				APIResponse: APIResponse{Code: 0, Message: "success"},
				Record: []Geofence{
					{ID: 1, GeofenceName: "Work", EFenceType: 2, Radius: 500},
				},
			}
		default:
			response = APIResponse{Code: 0, Message: "success"}
		}

		json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	client := NewClientWithBaseURL(server.URL, "test", "pass")

	// Test Mileage Report
	mileage, err := client.GetMileageReport("token", []string{"1234567890"}, 0, 0)
	if err != nil {
		t.Errorf("GetMileageReport failed: %v", err)
	}
	if mileage.Record[0].Mileage != 123.45 {
		t.Errorf("Expected mileage 123.45, got %v", mileage.Record[0].Mileage)
	}

	// Test Messaging
	err = client.SendBroadcastMessage("token", []string{"subuser1"}, "hello")
	if err != nil {
		t.Errorf("SendBroadcastMessage failed: %v", err)
	}

	// Test Sub-customer List
	users, err := client.GetSubCustomerList("token", "")
	if err != nil {
		t.Errorf("GetSubCustomerList failed: %v", err)
	}
	if users.Record[0].Account != "subuser1" {
		t.Errorf("Expected account subuser1, got %v", users.Record[0].Account)
	}

	// Test Alert Settings
	settings, err := client.GetDeviceAlertSettings("token", "1234567890")
	if err != nil {
		t.Errorf("GetDeviceAlertSettings failed: %v", err)
	}
	if settings.Record[0].Threshold != "100" {
		t.Errorf("Expected threshold 100, got %v", settings.Record[0].Threshold)
	}

	// Test Geofence List
	geofences, err := client.GetGeofenceList("token", "test", 1, 10)
	if err != nil {
		t.Errorf("GetGeofenceList failed: %v", err)
	}
	if geofences.Record[0].GeofenceName != "Work" {
		t.Errorf("Expected geofencename Work, got %v", geofences.Record[0].GeofenceName)
	}
}

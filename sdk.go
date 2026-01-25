package protrack365

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client represents the ProTrack365 API client
type Client struct {
	BaseURL    string
	Account    string
	Password   string
	httpClient *http.Client
}

// NewClient creates a new ProTrack365 API client
func NewClient(account, password string) *Client {
	return &Client{
		BaseURL:    "http://api.protrack365.com",
		Account:    account,
		Password:   password,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientWithBaseURL creates a new client with custom base URL
func NewClientWithBaseURL(baseURL, account, password string) *Client {
	return &Client{
		BaseURL:    baseURL,
		Account:    account,
		Password:   password,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// SetHTTPClient sets a custom HTTP client
func (c *Client) SetHTTPClient(client *http.Client) {
	c.httpClient = client
}

// APIResponse represents the standard API response structure
type APIResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// AuthResponse represents the authorization response
type AuthResponse struct {
	APIResponse
	Record struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	} `json:"record"`
}

// TrackData represents GPS tracking data
type TrackData struct {
	IMEI           string  `json:"imei"`
	ServerTime     int64   `json:"servertime"`
	GPSTime        int64   `json:"gpstime"`
	HeartTime      int64   `json:"hearttime"`
	SystemTime     int64   `json:"systemtime"`
	Longitude      float64 `json:"longitude"`
	Latitude       float64 `json:"latitude"`
	Course         int     `json:"course"`
	Speed          int     `json:"speed"`
	AccTime        int64   `json:"acctime"`
	AccStatus      int     `json:"accstatus"`
	DoorStatus     int     `json:"doorstatus"`
	ChargeStatus   int     `json:"chargestatus"`
	OilPowerStatus int     `json:"oilpowerstatus"`
	DefenceStatus  int     `json:"defencestatus"`
	DataStatus     int     `json:"datastatus"`
	Battery        int     `json:"battery"`
}

// TrackResponse represents the track API response
type TrackResponse struct {
	APIResponse
	Record []TrackData `json:"record"`
}

// PlaybackResponse represents the playback API response
type PlaybackResponse struct {
	APIResponse
	Record string `json:"record"`
}

// PlaybackPoint represents a single GPS point from playback data
type PlaybackPoint struct {
	Longitude float64
	Latitude  float64
	GPSTime   int64
	Speed     int
	Course    int
}

// CommandResponse represents the command send response
type CommandResponse struct {
	APIResponse
	Record struct {
		CommandID string `json:"commandid"`
	} `json:"record"`
}

// CommandQueryResponse represents the command query response
type CommandQueryResponse struct {
	APIResponse
	Record struct {
		Response      string `json:"response"`
		CommandStatus int    `json:"commandstatus"`
	} `json:"record"`
}

// Device represents device information
type Device struct {
	IMEI            string `json:"imei"`
	DeviceName      string `json:"devicename"`
	DeviceType      string `json:"devicetype"`
	PlateNumber     string `json:"platenumber"`
	OnlineTime      int64  `json:"onlinetime"`
	PlatformDueTime int64  `json:"platformduetime"`
}

// DeviceListResponse represents the device list response
type DeviceListResponse struct {
	APIResponse
	Record []Device `json:"record"`
}

// AlarmResponse represents the alarm list response
type AlarmResponse struct {
	APIResponse
	Record string `json:"record"`
}

// AlarmData represents parsed alarm information
type AlarmData struct {
	AlarmType  int
	Longitude  float64
	Latitude   float64
	GPSTime    int64
	SystemTime int64
	Speed      int
	Course     int
	GeofenceID int
}

// UserInfo represents user account information
type UserInfo struct {
	Account     string `json:"account"`
	Username    string `json:"username"`
	Email       string `json:"email"`
	Mobile      string `json:"mobile"`
	Telephone   string `json:"telephone"`
	CreateTime  int64  `json:"createtime"`
	RoleType    int    `json:"roletype"`
	BlockStatus int    `json:"blockstatus"`
}

// UserInfoResponse represents the user info response
type UserInfoResponse struct {
	APIResponse
	Record UserInfo `json:"record"`
}

// UserListResponse represents the sub-customer list response
type UserListResponse struct {
	APIResponse
	Record []UserInfo `json:"record"`
}

// MileageData represents mileage information for a device
type MileageData struct {
	IMEI    string  `json:"imei"`
	Mileage float64 `json:"mileage"`
}

// MileageResponse represents the mileage API response
type MileageResponse struct {
	APIResponse
	Record []MileageData `json:"record"`
}

// AlertSetting represents a single alert configuration
type AlertSetting struct {
	AlertType int    `json:"alerttype"`
	Threshold string `json:"threshold"`
	OnStatus  int    `json:"onstatus"`
}

// AlertSettingsResponse represents the alert settings API response
type AlertSettingsResponse struct {
	APIResponse
	Record []AlertSetting `json:"record"`
}

// Geofence represents a geofence configuration
type Geofence struct {
	ID           int     `json:"id"`
	GeofenceName string  `json:"geofencename"`
	AlarmType    int     `json:"alarmtype"`
	EFenceType   int     `json:"efencetype"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Radius       int     `json:"radius"`
	Points       string  `json:"points"`
}

// GeofenceListResponse represents the geofence list response
type GeofenceListResponse struct {
	APIResponse
	Record []Geofence `json:"record"`
}

// DeviceGeofenceConfig represents geofence configuration for a device
type DeviceGeofenceConfig struct {
	GeofenceID int `json:"id"`
	Status     int `json:"status"`
}

// DeviceGeofenceResponse represents the device geofence list response
type DeviceGeofenceResponse struct {
	APIResponse
	Record []DeviceGeofenceConfig `json:"record"`
}

// AlarmType constants
const (
	AlarmTypeSOS               = 1
	AlarmTypeLowBattery        = 2
	AlarmTypePowerDisconnect   = 3
	AlarmTypeVibration         = 4
	AlarmTypeGeofenceIn        = 5
	AlarmTypeGeofenceOut       = 6
	AlarmTypeSpeeding          = 7
	AlarmTypeCarMove           = 8
	AlarmTypeEngineOn          = 9
	AlarmTypeEngineOff         = 10
	AlarmTypeTireTemperature   = 11
	AlarmTypeTireLeakPressure  = 12
	AlarmTypeTireLowPressure   = 13
	AlarmTypeTireHighPressure  = 14
	AlarmTypeGPSDeadZoneIn     = 15
	AlarmTypeGPSDeadZoneOut    = 16
	AlarmTypeOBDDTC            = 17
	AlarmTypeDisassemble       = 18
	AlarmTypePowerOff          = 19
	AlarmTypeCollision         = 20
	AlarmTypeDrop              = 21
	AlarmTypeRoute             = 22
	AlarmTypeRapidAcceleration = 23
	AlarmTypeRapidDeceleration = 24
	AlarmTypeSharpTurn         = 25
	AlarmTypeDoorOpen          = 26
	AlarmTypeDoorClose         = 27
	AlarmTypeOffline           = 28
	AlarmTypeEngineIdle        = 29
	AlarmTypeParking           = 30
	AlarmTypeOilLeak           = 31
	AlarmTypeOilTheft          = 32
	AlarmTypeJamming           = 33
	AlarmTypeRestrictedDriving = 34
	AlarmTypeLowTemperature    = 35
	AlarmTypeHighTemperature   = 36
	AlarmTypeDumpSwitchOn      = 37
	AlarmTypeDumpSwitchOff     = 38
	AlarmTypeArm               = 39
	AlarmTypeRollover          = 40
	AlarmTypeFatigueDriving    = 41
	AlarmTypeLackBreakFatigue  = 42
	AlarmTypeLowOil            = 43
	AlarmTypeLowExternalBat    = 44
)

// Command constants
const (
	CommandStopEngine    = "RELAY,1"
	CommandRestoreEngine = "RELAY,0"
	CommandReset         = "RESET"
	CommandLockDoor      = "LOCKDOOR"
	CommandUnlockDoor    = "UNLOCKDOOR"
)

// GeofenceAlarmType constants
const (
	GeofenceAlarmOut   = 0
	GeofenceAlarmIn    = 1
	GeofenceAlarmInOut = 2
)

// generateSignature creates MD5 signature for authentication
func (c *Client) generateSignature(timestamp int64) string {
	passwordHash := fmt.Sprintf("%x", md5.Sum([]byte(c.Password)))
	signatureString := passwordHash + strconv.FormatInt(timestamp, 10)
	return fmt.Sprintf("%x", md5.Sum([]byte(signatureString)))
}

// makeRequest performs HTTP request and handles common response parsing
func (c *Client) makeRequest(method, endpoint string, params url.Values) ([]byte, error) {
	var reqURL string
	if method == "GET" && len(params) > 0 {
		reqURL = fmt.Sprintf("%s%s?%s", c.BaseURL, endpoint, params.Encode())
	} else {
		reqURL = fmt.Sprintf("%s%s", c.BaseURL, endpoint)
	}

	var req *http.Request
	var err error

	if method == "POST" && len(params) > 0 {
		req, err = http.NewRequest(method, reqURL, strings.NewReader(params.Encode()))
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req, err = http.NewRequest(method, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	return body, nil
}

// GetAccessToken retrieves an access token for API authentication
func (c *Client) GetAccessToken() (*AuthResponse, error) {
	timestamp := time.Now().Unix()
	signature := c.generateSignature(timestamp)

	params := url.Values{
		"time":      {strconv.FormatInt(timestamp, 10)},
		"account":   {c.Account},
		"signature": {signature},
	}

	body, err := c.makeRequest("GET", "/api/authorization", params)
	if err != nil {
		return nil, err
	}

	var response AuthResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// GetLatestTrackingData retrieves the latest GPS coordinates for specified devices
func (c *Client) GetLatestTrackingData(accessToken string, imeis []string) (*TrackResponse, error) {
	if len(imeis) > 100 {
		return nil, fmt.Errorf("maximum 100 IMEIs allowed per request")
	}

	params := url.Values{
		"access_token": {accessToken},
		"imeis":        {strings.Join(imeis, ",")},
	}

	body, err := c.makeRequest("GET", "/api/track", params)
	if err != nil {
		return nil, err
	}

	var response TrackResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// GetPlaybackData retrieves GPS data for a device within a time period
func (c *Client) GetPlaybackData(accessToken, imei string, beginTime, endTime int64) (*PlaybackResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
		"begintime":    {strconv.FormatInt(beginTime, 10)},
		"endtime":      {strconv.FormatInt(endTime, 10)},
	}

	body, err := c.makeRequest("GET", "/api/playback", params)
	if err != nil {
		return nil, err
	}

	var response PlaybackResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// ParsePlaybackData parses the semicolon-separated playback data into structured format
func ParsePlaybackData(data string) ([]PlaybackPoint, error) {
	if data == "" {
		return []PlaybackPoint{}, nil
	}

	points := strings.Split(data, ";")
	result := make([]PlaybackPoint, 0, len(points))

	for _, point := range points {
		if point == "" {
			continue
		}

		parts := strings.Split(point, ",")
		if len(parts) != 5 {
			continue
		}

		longitude, err := strconv.ParseFloat(parts[0], 64)
		if err != nil {
			continue
		}

		latitude, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			continue
		}

		gpsTime, err := strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			continue
		}

		speed, err := strconv.Atoi(parts[3])
		if err != nil {
			continue
		}

		course, err := strconv.Atoi(parts[4])
		if err != nil {
			continue
		}

		result = append(result, PlaybackPoint{
			Longitude: longitude,
			Latitude:  latitude,
			GPSTime:   gpsTime,
			Speed:     speed,
			Course:    course,
		})
	}

	return result, nil
}

// CreateGeofence creates a circular geofence for a device
func (c *Client) CreateGeofence(accessToken, imei, name string, alarmType int, longitude, latitude float64, radius int) error {
	if radius < 100 || radius > 5000 {
		return fmt.Errorf("radius must be between 100 and 5000 meters")
	}

	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
		"efencename":   {name},
		"alarmtype":    {strconv.Itoa(alarmType)},
		"longitude":    {strconv.FormatFloat(longitude, 'f', -1, 64)},
		"latitude":     {strconv.FormatFloat(latitude, 'f', -1, 64)},
		"radius":       {strconv.Itoa(radius)},
	}

	body, err := c.makeRequest("POST", "/api/geofence/create", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// SendCommand sends a command to a device
func (c *Client) SendCommand(accessToken, imei, command string) (*CommandResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
		"command":      {command},
	}

	body, err := c.makeRequest("POST", "/api/command/send", params)
	if err != nil {
		return nil, err
	}

	var response CommandResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// QueryCommand queries the status of a previously sent command
func (c *Client) QueryCommand(accessToken, commandID string) (*CommandQueryResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"commandid":    {commandID},
	}

	body, err := c.makeRequest("POST", "/api/command/query", params)
	if err != nil {
		return nil, err
	}

	var response CommandQueryResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// WaitForCommandCompletion sends a command and waits for completion (up to 30 seconds)
func (c *Client) WaitForCommandCompletion(accessToken, imei, command string) (*CommandQueryResponse, error) {
	// Send command
	sendResp, err := c.SendCommand(accessToken, imei, command)
	if err != nil {
		return nil, fmt.Errorf("failed to send command: %w", err)
	}

	// Query command status up to 30 times (30 seconds)
	for i := 0; i < 30; i++ {
		time.Sleep(1 * time.Second)

		queryResp, err := c.QueryCommand(accessToken, sendResp.Record.CommandID)
		if err != nil {
			return nil, fmt.Errorf("failed to query command: %w", err)
		}

		if queryResp.Record.CommandStatus == 1 {
			return queryResp, nil
		}
	}

	return nil, fmt.Errorf("command timeout after 30 seconds")
}

// GetDeviceList retrieves the list of devices (maximum 500 devices)
// type: 1-all (default), 2-online, 3-offline
func (c *Client) GetDeviceList(accessToken, account string, deviceType int) (*DeviceListResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
	}
	if account != "" {
		params.Set("account", account)
	}
	if deviceType > 0 {
		params.Set("type", strconv.Itoa(deviceType))
	}

	body, err := c.makeRequest("GET", "/api/device/list", params)
	if err != nil {
		return nil, err
	}

	var response DeviceListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// GetDeviceDetails retrieves device details for specific IMEIs (maximum 100 IMEIs)
func (c *Client) GetDeviceDetails(accessToken string, imeis []string) (*DeviceListResponse, error) {
	if len(imeis) > 100 {
		return nil, fmt.Errorf("maximum 100 IMEIs allowed per request")
	}

	params := url.Values{
		"access_token": {accessToken},
		"imeis":        {strings.Join(imeis, ",")},
	}

	body, err := c.makeRequest("GET", "/api/device/detail", params)
	if err != nil {
		return nil, err
	}

	var response DeviceListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// GetAlarmList retrieves alarm data for a device within a time period
func (c *Client) GetAlarmList(accessToken, imei string, beginTime, endTime int64) (*AlarmResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
		"begintime":    {strconv.FormatInt(beginTime, 10)},
		"endtime":      {strconv.FormatInt(endTime, 10)},
	}

	body, err := c.makeRequest("GET", "/api/alarm/list", params)
	if err != nil {
		return nil, err
	}

	var response AlarmResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// ParseAlarmData parses the semicolon-separated alarm data into structured format
func ParseAlarmData(data string) ([]AlarmData, error) {
	if data == "" {
		return []AlarmData{}, nil
	}

	alarms := strings.Split(data, ";")
	result := make([]AlarmData, 0, len(alarms))

	for _, alarm := range alarms {
		if alarm == "" {
			continue
		}

		parts := strings.Split(alarm, ",")
		if len(parts) != 8 {
			continue
		}

		alarmType, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}

		longitude, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			continue
		}

		latitude, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			continue
		}

		gpsTime, err := strconv.ParseInt(parts[3], 10, 64)
		if err != nil {
			continue
		}

		systemTime, err := strconv.ParseInt(parts[4], 10, 64)
		if err != nil {
			continue
		}

		speed, err := strconv.Atoi(parts[5])
		if err != nil {
			continue
		}

		course, err := strconv.Atoi(parts[6])
		if err != nil {
			continue
		}

		geofenceID, err := strconv.Atoi(parts[7])
		if err != nil {
			continue
		}

		result = append(result, AlarmData{
			AlarmType:  alarmType,
			Longitude:  longitude,
			Latitude:   latitude,
			GPSTime:    gpsTime,
			SystemTime: systemTime,
			Speed:      speed,
			Course:     course,
			GeofenceID: geofenceID,
		})
	}

	return result, nil
}

// BlockUser blocks a user account
func (c *Client) BlockUser(accessToken, account string) error {
	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
	}

	body, err := c.makeRequest("POST", "/api/user/block", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// UnblockUser unblocks a user account
func (c *Client) UnblockUser(accessToken, account string) error {
	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
	}

	body, err := c.makeRequest("POST", "/api/user/unblock", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// GetUserInfo retrieves user account information
func (c *Client) GetUserInfo(accessToken, account string) (*UserInfoResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
	}

	body, err := c.makeRequest("GET", "/api/user/info", params)
	if err != nil {
		return nil, err
	}

	var response UserInfoResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// GetAlarmTypeName returns a human-readable name for an alarm type
func GetAlarmTypeName(alarmType int) string {
	switch alarmType {
	case AlarmTypeSOS:
		return "SOS Alarm"
	case AlarmTypeLowBattery:
		return "Low Battery Alarm"
	case AlarmTypePowerDisconnect:
		return "Power Disconnect Alarm"
	case AlarmTypeVibration:
		return "Vibration Alarm"
	case AlarmTypeGeofenceIn:
		return "Geofence In Alarm"
	case AlarmTypeGeofenceOut:
		return "Geofence Out Alarm"
	case AlarmTypeSpeeding:
		return "Speeding Alarm"
	case AlarmTypeCarMove:
		return "Car Move Alarm"
	case AlarmTypeEngineOn:
		return "Engine On"
	case AlarmTypeEngineOff:
		return "Engine Off"
	case AlarmTypeTireTemperature:
		return "Tire Temperature Alarm"
	case AlarmTypeTireLeakPressure:
		return "Tire Leak Pressure Alarm"
	case AlarmTypeTireLowPressure:
		return "Tire Low Pressure Alarm"
	case AlarmTypeTireHighPressure:
		return "Tire High Pressure Alarm"
	case AlarmTypeGPSDeadZoneIn:
		return "GPS Dead Zone In Alarm"
	case AlarmTypeGPSDeadZoneOut:
		return "GPS Dead Zone Out Alarm"
	case AlarmTypeOBDDTC:
		return "OBD DTC Alarm"
	case AlarmTypeDisassemble:
		return "Disassemble Alarm"
	case AlarmTypePowerOff:
		return "Power Off Alarm"
	case AlarmTypeCollision:
		return "Collision Alarm"
	case AlarmTypeDrop:
		return "Drop Alarm"
	case AlarmTypeRoute:
		return "Route Alarm"
	case AlarmTypeRapidAcceleration:
		return "Rapid Acceleration Alarm"
	case AlarmTypeRapidDeceleration:
		return "Rapid Deceleration Alarm"
	case AlarmTypeSharpTurn:
		return "Sharp Turn Alarm"
	case AlarmTypeDoorOpen:
		return "Door Open Alarm"
	case AlarmTypeDoorClose:
		return "Door Close Alarm"
	case AlarmTypeOffline:
		return "Offline Alarm"
	case AlarmTypeEngineIdle:
		return "Engine Idle Alarm"
	case AlarmTypeParking:
		return "Parking Alarm"
	case AlarmTypeOilLeak:
		return "Oil Leak Alert"
	case AlarmTypeOilTheft:
		return "Oil Theft Alert"
	case AlarmTypeJamming:
		return "Jamming Alarm"
	case AlarmTypeRestrictedDriving:
		return "Restricted Driving Alarm"
	case AlarmTypeLowTemperature:
		return "Low Temperature Alarm"
	case AlarmTypeHighTemperature:
		return "High Temperature Alarm"
	case AlarmTypeDumpSwitchOn:
		return "Dump Switch On Alarm"
	case AlarmTypeDumpSwitchOff:
		return "Dump Switch Off Alarm"
	case AlarmTypeArm:
		return "Arm Alarm"
	case AlarmTypeRollover:
		return "Rollover Alarm"
	case AlarmTypeFatigueDriving:
		return "Fatigue Driving Alarm"
	case AlarmTypeLackBreakFatigue:
		return "Lack Break Fatigue Driving Alarm"
	case AlarmTypeLowOil:
		return "Low Oil Alarm"
	case AlarmTypeLowExternalBat:
		return "Low External Battery Alarm"
	default:
		return "Unknown Alarm"
	}
}

// GetMileageReport retrieves total distance traveled by devices in a given interval
func (c *Client) GetMileageReport(accessToken string, imeis []string, beginTime, endTime int64) (*MileageResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imeis":        {strings.Join(imeis, ",")},
		"begintime":    {strconv.FormatInt(beginTime, 10)},
		"endtime":      {strconv.FormatInt(endTime, 10)},
	}

	body, err := c.makeRequest("GET", "/api/device/mileage", params)
	if err != nil {
		return nil, err
	}

	var response MileageResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// SendBroadcastMessage sends a message to multiple accounts
func (c *Client) SendBroadcastMessage(accessToken string, accounts []string, content string) error {
	if len(content) > 300 {
		return fmt.Errorf("content exceeds maximum length of 300 characters")
	}

	params := url.Values{
		"access_token": {accessToken},
		"accounts":     {strings.Join(accounts, ",")},
		"content":      {content},
	}

	body, err := c.makeRequest("POST", "/api/message/send", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// GetSubCustomerList retrieves the list of sub-customers
func (c *Client) GetSubCustomerList(accessToken, account string) (*UserListResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
	}
	if account != "" {
		params.Set("account", account)
	}

	body, err := c.makeRequest("GET", "/api/user/list", params)
	if err != nil {
		return nil, err
	}

	var response UserListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// SetUserPassword sets a new password for a user account
func (c *Client) SetUserPassword(accessToken, account, password string) error {
	// Password must be 32-char lowercase MD5 hash
	passwordHash := fmt.Sprintf("%x", md5.Sum([]byte(password)))

	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
		"password":     {passwordHash},
	}

	body, err := c.makeRequest("POST", "/api/user/password/set", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// GetDeviceAlertSettings retrieves alarm settings for a device
func (c *Client) GetDeviceAlertSettings(accessToken, imei string) (*AlertSettingsResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
	}

	body, err := c.makeRequest("GET", "/api/device/alertsettings/get", params)
	if err != nil {
		return nil, err
	}

	var response AlertSettingsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// SetDeviceAlertSettings modifies alarm settings for a device
func (c *Client) SetDeviceAlertSettings(accessToken, imei string, settings []AlertSetting) error {
	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return fmt.Errorf("failed to marshal settings: %w", err)
	}

	params := url.Values{
		"access_token":  {accessToken},
		"imei":          {imei},
		"alertsettings": {string(settingsJSON)},
	}

	body, err := c.makeRequest("POST", "/api/device/alertsettings/set", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// GetGeofenceList retrieves geofences for an account
func (c *Client) GetGeofenceList(accessToken, account string, pageNumber, pageSize int) (*GeofenceListResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
		"pagenumber":   {strconv.Itoa(pageNumber)},
		"pagesize":     {strconv.Itoa(pageSize)},
	}

	body, err := c.makeRequest("GET", "/api/geofence/list", params)
	if err != nil {
		return nil, err
	}

	var response GeofenceListResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// DeleteGeofence deletes a geofence by ID
func (c *Client) DeleteGeofence(accessToken string, geofenceID int) error {
	params := url.Values{
		"access_token": {accessToken},
		"id":           {strconv.Itoa(geofenceID)},
	}

	body, err := c.makeRequest("GET", "/api/geofence/delete", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// GetDeviceGeofences retrieves geofences associated with a device
func (c *Client) GetDeviceGeofences(accessToken, imei string) (*DeviceGeofenceResponse, error) {
	params := url.Values{
		"access_token": {accessToken},
		"imei":         {imei},
	}

	body, err := c.makeRequest("GET", "/api/device/geofence", params)
	if err != nil {
		return nil, err
	}

	var response DeviceGeofenceResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return nil, fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return &response, nil
}

// SetDeviceGeofences associates geofences with devices
func (c *Client) SetDeviceGeofences(accessToken string, imeis []string, configs []DeviceGeofenceConfig) error {
	configsJSON, err := json.Marshal(configs)
	if err != nil {
		return fmt.Errorf("failed to marshal configs: %w", err)
	}

	params := url.Values{
		"access_token":    {accessToken},
		"imeis":           {strings.Join(imeis, ",")},
		"geofenceconfigs": {string(configsJSON)},
	}

	body, err := c.makeRequest("POST", "/api/device/geofence/set", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// CreateGeofenceV2 creates a circle or polygon geofence
// eFenceType: 2-circle, 3-polygon
func (c *Client) CreateGeofenceV2(accessToken, account, name string, alarmType, eFenceType int, longitude, latitude float64, radius int, points string) error {
	params := url.Values{
		"access_token": {accessToken},
		"account":      {account},
		"geofencename": {name},
		"alarmtype":    {strconv.Itoa(alarmType)},
		"efencetype":   {strconv.Itoa(eFenceType)},
	}

	if eFenceType == 2 {
		params.Set("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))
		params.Set("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
		params.Set("radius", strconv.Itoa(radius))
	} else if eFenceType == 3 {
		params.Set("points", points)
	}

	body, err := c.makeRequest("POST", "/api/geofence/create2", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

// ModifyGeofence modifies an existing geofence
func (c *Client) ModifyGeofence(accessToken string, geofenceID int, name string, alarmType, eFenceType int, longitude, latitude float64, radius int, points string) error {
	params := url.Values{
		"access_token": {accessToken},
		"id":           {strconv.Itoa(geofenceID)},
		"geofencename": {name},
		"alarmtype":    {strconv.Itoa(alarmType)},
		"efencetype":   {strconv.Itoa(eFenceType)},
	}

	if eFenceType == 2 {
		params.Set("longitude", strconv.FormatFloat(longitude, 'f', -1, 64))
		params.Set("latitude", strconv.FormatFloat(latitude, 'f', -1, 64))
		params.Set("radius", strconv.Itoa(radius))
	} else if eFenceType == 3 {
		params.Set("points", points)
	}

	body, err := c.makeRequest("POST", "/api/geofence/edit", params)
	if err != nil {
		return err
	}

	var response APIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}

	if response.Code != 0 {
		return fmt.Errorf("API error (code %d): %s", response.Code, response.Message)
	}

	return nil
}

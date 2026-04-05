package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const baseURL = "http://localhost:8080"

func TestE2E_BookingFlow(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	// ---------------------------------------------------------
	// ШАГ 0: Получаем токены /dummyLogin
	// ---------------------------------------------------------
	adminLoginBody := map[string]interface{}{"role": "admin"}
	adminLoginResp, err := makeRequest(client, "POST", "/dummyLogin", "", adminLoginBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, adminLoginResp.StatusCode, "Admin login failed")

	var adminTokenData struct {
		Token string `json:"token"`
	}
	err = json.Unmarshal(adminLoginResp.Body, &adminTokenData)
	require.NoError(t, err)
	adminToken := adminTokenData.Token
	t.Log(" -- Admin token received -- ")

	userLoginBody := map[string]interface{}{"role": "user"}
	userLoginResp, err := makeRequest(client, "POST", "/dummyLogin", "", userLoginBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, userLoginResp.StatusCode, "User login failed")

	var userTokenData struct {
		Token string `json:"token"`
	}
	err = json.Unmarshal(userLoginResp.Body, &userTokenData)
	require.NoError(t, err)
	userToken := userTokenData.Token
	t.Log(" -- User token received -- ")

	// ---------------------------------------------------------
	// ШАГ 1: Админ создает переговорку
	// POST /rooms/create
	// ---------------------------------------------------------
	roomReqBody := map[string]interface{}{
		"name":        "Test E2E Room",
		"description": "Room for automated testing",
	}
	roomResp, err := makeRequest(client, "POST", "/rooms/create", adminToken, roomReqBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, roomResp.StatusCode, "Failed to create room")

	var roomRespBody struct {
		Room struct {
			ID string `json:"id"`
		} `json:"room"`
	}
	err = json.Unmarshal(roomResp.Body, &roomRespBody)
	require.NoError(t, err)
	roomID := roomRespBody.Room.ID
	require.NotEmpty(t, roomID, "Room ID should not be empty")
	t.Logf(" -- Room created with ID: %s -- ", roomID)

	// ---------------------------------------------------------
	// ШАГ 2: Админ создает расписание для этой переговорки
	// POST /rooms/:roomId/schedule/create
	// ---------------------------------------------------------
	scheduleReqBody := map[string]interface{}{
		"daysOfWeek": []int{1, 2, 3, 4, 5, 6, 7},
		"startTime":  "08:00",
		"endTime":    "20:00",
	}
	schedulePath := fmt.Sprintf("/rooms/%s/schedule/create", roomID)
	scheduleResp, err := makeRequest(client, "POST", schedulePath, adminToken, scheduleReqBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, scheduleResp.StatusCode, "Failed to create schedule")
	t.Log(" -- Schedule created successfully -- ")

	// ---------------------------------------------------------
	// ШАГ 3: Юзер запрашивает свободные слоты (GET-запрос)
	// GET /rooms/:roomId/slots/list?date=YYYY-MM-DD
	// ---------------------------------------------------------
	targetDate := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02") // Завтрашний день
	
	slotsPath := fmt.Sprintf("/rooms/%s/slots/list?date=%s", roomID, targetDate)
	
	slotsResp, err := makeRequest(client, "GET", slotsPath, userToken, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, slotsResp.StatusCode, "Failed to fetch slots")

	var slotsData struct {
		Slots []struct {
			ID string `json:"id"`
		} `json:"slots"`
	}
	err = json.Unmarshal(slotsResp.Body, &slotsData)
	require.NoError(t, err)
	require.NotEmpty(t, slotsData.Slots, "Should have generated slots available")
	
	targetSlotID := slotsData.Slots[0].ID
	t.Logf(" -- Fetched available slots. Selected Slot ID: %s -- ", targetSlotID)

	// ---------------------------------------------------------
	// ШАГ 4: Юзер создает бронь
	// POST /bookings/create
	// ---------------------------------------------------------
	bookingReqBody := map[string]interface{}{
		"slotId": targetSlotID,
	}
	bookingResp, err := makeRequest(client, "POST", "/bookings/create", userToken, bookingReqBody)
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, bookingResp.StatusCode, "Failed to create booking")

	var bookingData struct {
		Booking struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"booking"`
	}
	err = json.Unmarshal(bookingResp.Body, &bookingData)
	require.NoError(t, err)
	bookingID := bookingData.Booking.ID
	require.NotEmpty(t, bookingID)
	t.Logf(" -- Booking created successfully. Booking ID: %s -- ", bookingID)

	// ---------------------------------------------------------
	// ШАГ 5: Отмена брони пользователем
	// POST /bookings/:bookingId/cancel
	// ---------------------------------------------------------
	cancelPath := fmt.Sprintf("/bookings/%s/cancel", bookingID)
	cancelResp, err := makeRequest(client, "POST", cancelPath, userToken, nil)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, cancelResp.StatusCode, "Failed to cancel booking")

	var cancelData struct {
		Booking struct {
			Status string `json:"status"`
		} `json:"booking"`
	}
	err = json.Unmarshal(cancelResp.Body, &cancelData)
	require.NoError(t, err)
	require.Equal(t, "cancelled", cancelData.Booking.Status, "Booking status should be cancelled")
	
	t.Log(" -- Booking cancelled successfully -- ")
}

type responseWrapper struct {
	StatusCode int
	Body       []byte
}

func makeRequest(client *http.Client, method, path, token string, body map[string]interface{}) (responseWrapper, error) {
	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			return responseWrapper{}, err
		}
	}

	req, err := http.NewRequest(method, baseURL+path, bytes.NewBuffer(reqBody))
	if err != nil {
		return responseWrapper{}, err
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return responseWrapper{}, err
	}
	defer resp.Body.Close()

	buf := new(bytes.Buffer)
	buf.ReadFrom(resp.Body)

	return responseWrapper{
		StatusCode: resp.StatusCode,
		Body:       buf.Bytes(),
	}, nil
}
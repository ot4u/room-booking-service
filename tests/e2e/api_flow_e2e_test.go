package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

const baseURL = "http://localhost:8081"

type tokenResponse struct {
	Token string `json:"token"`
}

type userResponse struct {
	User struct {
		ID    string `json:"id"`
		Email string `json:"email"`
		Role  string `json:"role"`
	} `json:"user"`
}

type roomResponse struct {
	Room struct {
		ID string `json:"id"`
	} `json:"room"`
}

type slotsResponse struct {
	Slots []struct {
		ID string `json:"id"`
	} `json:"slots"`
}

type bookingResponse struct {
	Booking struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		SlotID string `json:"slotId"`
	} `json:"booking"`
}

type myBookingsResponse struct {
	Bookings []struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		SlotID string `json:"slotId"`
	} `json:"bookings"`
}

func TestBookingFlowE2E(t *testing.T) {
	client := newHTTPClient(t)

	adminToken := dummyLogin(t, client, "admin")
	userToken := registerAndLoginUser(t, client)
	date, weekday := nextBookableDate()

	roomID := createRoom(t, client, adminToken, uniqueRoomName("e2e-booking"))
	createSchedule(t, client, adminToken, roomID, weekday)

	slotID := firstAvailableSlot(t, client, userToken, roomID, date)
	booking := createBooking(t, client, userToken, slotID)

	if booking.Booking.ID == "" {
		t.Fatal("expected booking id to be set")
	}
	if booking.Booking.Status != "active" {
		t.Fatalf("expected booking status active, got %q", booking.Booking.Status)
	}
	if booking.Booking.SlotID != slotID {
		t.Fatalf("expected slot id %q, got %q", slotID, booking.Booking.SlotID)
	}

	myBookings := listMyBookings(t, client, userToken)
	if !containsBooking(myBookings, booking.Booking.ID, "active") {
		t.Fatalf("expected bookings/my to contain active booking %q", booking.Booking.ID)
	}
}

func TestCancelBookingE2E(t *testing.T) {
	client := newHTTPClient(t)

	adminToken := dummyLogin(t, client, "admin")
	userToken := registerAndLoginUser(t, client)
	date, weekday := nextBookableDate()

	roomID := createRoom(t, client, adminToken, uniqueRoomName("e2e-cancel"))
	createSchedule(t, client, adminToken, roomID, weekday)

	slotID := firstAvailableSlot(t, client, userToken, roomID, date)
	booking := createBooking(t, client, userToken, slotID)
	cancelled := cancelBooking(t, client, userToken, booking.Booking.ID)

	if cancelled.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status, got %q", cancelled.Booking.Status)
	}

	myBookings := listMyBookings(t, client, userToken)
	if containsBooking(myBookings, booking.Booking.ID, "active") {
		t.Fatalf("expected booking %q to disappear from active bookings after cancel", booking.Booking.ID)
	}
}

func newHTTPClient(t *testing.T) *http.Client {
	t.Helper()

	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, baseURL+"/_info", nil)
	if err != nil {
		t.Fatalf("build health request: %v", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Skipf("e2e environment is not available at %s: %v", baseURL, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Skipf("e2e environment healthcheck returned status %d", resp.StatusCode)
	}

	return client
}

func dummyLogin(t *testing.T, client *http.Client, role string) string {
	t.Helper()

	var resp tokenResponse
	doJSON(t, client, http.MethodPost, "/dummyLogin", "", map[string]string{"role": role}, http.StatusOK, &resp)
	if resp.Token == "" {
		t.Fatal("expected token from /dummyLogin")
	}
	return resp.Token
}

func registerAndLoginUser(t *testing.T, client *http.Client) string {
	t.Helper()

	email := fmt.Sprintf("e2e-user-%d@example.com", time.Now().UTC().UnixNano())
	password := "password123"

	var registerResp userResponse
	doJSON(t, client, http.MethodPost, "/register", "", map[string]string{
		"email":    email,
		"password": password,
		"role":     "user",
	}, http.StatusCreated, &registerResp)

	if registerResp.User.Email != email {
		t.Fatalf("expected registered email %q, got %q", email, registerResp.User.Email)
	}

	var loginResp tokenResponse
	doJSON(t, client, http.MethodPost, "/login", "", map[string]string{
		"email":    email,
		"password": password,
	}, http.StatusOK, &loginResp)

	if loginResp.Token == "" {
		t.Fatal("expected token from /login")
	}

	return loginResp.Token
}

func createRoom(t *testing.T, client *http.Client, token, name string) string {
	t.Helper()

	payload := map[string]any{
		"name":        name,
		"description": "e2e room",
		"capacity":    10,
	}

	var resp roomResponse
	doJSON(t, client, http.MethodPost, "/rooms/create", token, payload, http.StatusCreated, &resp)
	if resp.Room.ID == "" {
		t.Fatal("expected room id in response")
	}
	return resp.Room.ID
}

func createSchedule(t *testing.T, client *http.Client, token, roomID string, weekday int) {
	t.Helper()

	payload := map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{weekday},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}

	doJSON(t, client, http.MethodPost, "/rooms/"+roomID+"/schedule/create", token, payload, http.StatusCreated, nil)
}

func firstAvailableSlot(t *testing.T, client *http.Client, token, roomID, date string) string {
	t.Helper()

	var resp slotsResponse
	doJSON(t, client, http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, token, nil, http.StatusOK, &resp)
	if len(resp.Slots) == 0 {
		t.Fatal("expected available slots")
	}
	return resp.Slots[0].ID
}

func createBooking(t *testing.T, client *http.Client, token, slotID string) bookingResponse {
	t.Helper()

	payload := map[string]any{
		"slotId":               slotID,
		"createConferenceLink": true,
	}

	var resp bookingResponse
	doJSON(t, client, http.MethodPost, "/bookings/create", token, payload, http.StatusCreated, &resp)
	return resp
}

func cancelBooking(t *testing.T, client *http.Client, token, bookingID string) bookingResponse {
	t.Helper()

	var resp bookingResponse
	doJSON(t, client, http.MethodPost, "/bookings/"+bookingID+"/cancel", token, nil, http.StatusOK, &resp)
	return resp
}

func listMyBookings(t *testing.T, client *http.Client, token string) myBookingsResponse {
	t.Helper()

	var resp myBookingsResponse
	doJSON(t, client, http.MethodGet, "/bookings/my", token, nil, http.StatusOK, &resp)
	return resp
}

func doJSON(t *testing.T, client *http.Client, method, path, token string, body any, wantStatus int, out any) {
	t.Helper()

	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
	}

	req, err := http.NewRequest(method, baseURL+path, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("build request %s %s: %v", method, path, err)
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != wantStatus {
		t.Fatalf("%s %s: expected status %d, got %d", method, path, wantStatus, resp.StatusCode)
	}

	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			t.Fatalf("decode response %s %s: %v", method, path, err)
		}
	}
}

func nextBookableDate() (string, int) {
	day := time.Now().UTC().AddDate(0, 0, 1)
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
		day = day.AddDate(0, 0, 1)
	}

	weekday := int(day.Weekday())
	if weekday == 0 {
		weekday = 7
	}

	return day.Format("2006-01-02"), weekday
}

func uniqueRoomName(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UTC().UnixNano())
}

func containsBooking(resp myBookingsResponse, bookingID, status string) bool {
	for _, booking := range resp.Bookings {
		if booking.ID == bookingID && booking.Status == status {
			return true
		}
	}
	return false
}

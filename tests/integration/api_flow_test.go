package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/avito-internships/test-backend-1-ot4u/internal/auth"
	conferencemock "github.com/avito-internships/test-backend-1-ot4u/internal/conference/mock"
	"github.com/avito-internships/test-backend-1-ot4u/internal/config"
	"github.com/avito-internships/test-backend-1-ot4u/internal/database"
	"github.com/avito-internships/test-backend-1-ot4u/internal/handler"
	"github.com/avito-internships/test-backend-1-ot4u/internal/middleware"
	"github.com/avito-internships/test-backend-1-ot4u/internal/repository"
	"github.com/avito-internships/test-backend-1-ot4u/internal/service"
)

type integrationEnv struct {
	baseURL string
	client  *http.Client
	pool    *pgxpool.Pool
}

type tokenEnvelope struct {
	Token string `json:"token"`
}

type roomEnvelope struct {
	Room struct {
		ID string `json:"id"`
	} `json:"room"`
}

type slotsEnvelope struct {
	Slots []struct {
		ID string `json:"id"`
	} `json:"slots"`
}

type bookingEnvelope struct {
	Booking struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		SlotID string `json:"slotId"`
		UserID string `json:"userId"`
	} `json:"booking"`
}

type bookingsEnvelope struct {
	Bookings []struct {
		ID     string `json:"id"`
		Status string `json:"status"`
		SlotID string `json:"slotId"`
	} `json:"bookings"`
}

func TestBookingFlow(t *testing.T) {
	env := newIntegrationEnv(t)

	adminToken := dummyLogin(t, env, "admin")
	userToken := dummyLogin(t, env, "user")
	date, weekday := nextBookableDate()

	roomID := createRoom(t, env, adminToken, "Integration Room")
	createSchedule(t, env, adminToken, roomID, weekday)

	slotID := firstAvailableSlot(t, env, userToken, roomID, date)
	booking := createBooking(t, env, userToken, slotID)

	require.Equal(t, "active", booking.Booking.Status)
	require.Equal(t, slotID, booking.Booking.SlotID)
	require.NotEmpty(t, booking.Booking.UserID)

	myBookings := listMyBookings(t, env, userToken)
	require.Len(t, myBookings.Bookings, 1)
	require.Equal(t, booking.Booking.ID, myBookings.Bookings[0].ID)
	require.Equal(t, "active", myBookings.Bookings[0].Status)
}

func TestCancelBookingFlow(t *testing.T) {
	env := newIntegrationEnv(t)

	adminToken := dummyLogin(t, env, "admin")
	userToken := dummyLogin(t, env, "user")
	date, weekday := nextBookableDate()

	roomID := createRoom(t, env, adminToken, "Cancellation Room")
	createSchedule(t, env, adminToken, roomID, weekday)

	slotID := firstAvailableSlot(t, env, userToken, roomID, date)
	booking := createBooking(t, env, userToken, slotID)

	cancelled := cancelBooking(t, env, userToken, booking.Booking.ID)
	require.Equal(t, booking.Booking.ID, cancelled.Booking.ID)
	require.Equal(t, "cancelled", cancelled.Booking.Status)

	myBookings := listMyBookings(t, env, userToken)
	require.Empty(t, myBookings.Bookings)
}

func newIntegrationEnv(t *testing.T) *integrationEnv {
	t.Helper()

	ctx := context.Background()
	container, dsn := startPostgres(t, ctx)

	require.NoError(t, database.Migrate(ctx, dsn))

	pool, err := database.NewPool(ctx, dsn)
	require.NoError(t, err)
	t.Cleanup(func() { pool.Close() })

	jwtSvc := auth.NewJWT("integration-secret", time.Hour)
	repo := repository.New(pool)
	txManager := repository.NewTxManager(pool)
	svc := service.New(service.Dependencies{
		Users:      repo,
		Rooms:      repo,
		Schedules:  repo,
		Slots:      repo,
		Bookings:   repo,
		Sessions:   repo,
		Tx:         txManager,
		JWT:        jwtSvc,
		Config:     config.Config{DatabaseURL: dsn, JWTSecret: "integration-secret", JWTTTL: time.Hour, SlotGenerationDays: 90},
		Conference: &conferencemock.Provider{},
	})

	server := handler.NewServer(handler.UseCases{
		Auth:      svc,
		Rooms:     svc,
		Schedules: svc,
		Slots:     svc,
		Bookings:  svc,
	})

	e := echo.New()
	e.HideBanner = true
	e.Use(echomw.Recover())
	e.Use(echomw.RequestID())
	e.Use(middleware.JWTAuth(jwtSvc, repo))
	handler.RegisterHandlers(e, server)

	httpServer := httptest.NewServer(e)
	t.Cleanup(httpServer.Close)
	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	return &integrationEnv{
		baseURL: httpServer.URL,
		client:  httpServer.Client(),
		pool:    pool,
	}
}

func startPostgres(t *testing.T, ctx context.Context) (testcontainers.Container, string) {
	t.Helper()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "postgres:15-alpine",
			ExposedPorts: []string{"5432/tcp"},
			Env: map[string]string{
				"POSTGRES_USER":     "postgres",
				"POSTGRES_PASSWORD": "password",
				"POSTGRES_DB":       "room_booking",
			},
			WaitingFor: wait.ForListeningPort("5432/tcp").WithStartupTimeout(60 * time.Second),
		},
		Started: true,
	})
	if err != nil {
		t.Skipf("docker is required for integration tests: %v", err)
	}

	host, err := container.Host(ctx)
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "5432/tcp")
	require.NoError(t, err)

	dsn := fmt.Sprintf("postgres://postgres:password@%s:%s/room_booking?sslmode=disable", host, port.Port())
	return container, dsn
}

func dummyLogin(t *testing.T, env *integrationEnv, role string) string {
	t.Helper()

	var resp tokenEnvelope
	doJSON(t, env, http.MethodPost, "/dummyLogin", "", map[string]string{"role": role}, http.StatusOK, &resp)
	require.NotEmpty(t, resp.Token)
	return resp.Token
}

func createRoom(t *testing.T, env *integrationEnv, token, name string) string {
	t.Helper()

	payload := map[string]any{
		"name":        name,
		"description": "integration test room",
		"capacity":    8,
	}

	var resp roomEnvelope
	doJSON(t, env, http.MethodPost, "/rooms/create", token, payload, http.StatusCreated, &resp)
	require.NotEmpty(t, resp.Room.ID)
	return resp.Room.ID
}

func createSchedule(t *testing.T, env *integrationEnv, token, roomID string, weekday int) {
	t.Helper()

	payload := map[string]any{
		"roomId":     roomID,
		"daysOfWeek": []int{weekday},
		"startTime":  "09:00",
		"endTime":    "18:00",
	}

	doJSON(t, env, http.MethodPost, "/rooms/"+roomID+"/schedule/create", token, payload, http.StatusCreated, nil)
}

func firstAvailableSlot(t *testing.T, env *integrationEnv, token, roomID, date string) string {
	t.Helper()

	var resp slotsEnvelope
	doJSON(t, env, http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, token, nil, http.StatusOK, &resp)
	require.NotEmpty(t, resp.Slots)
	require.NotEmpty(t, resp.Slots[0].ID)
	return resp.Slots[0].ID
}

func createBooking(t *testing.T, env *integrationEnv, token, slotID string) bookingEnvelope {
	t.Helper()

	payload := map[string]any{
		"slotId":               slotID,
		"createConferenceLink": true,
	}

	var resp bookingEnvelope
	doJSON(t, env, http.MethodPost, "/bookings/create", token, payload, http.StatusCreated, &resp)
	return resp
}

func cancelBooking(t *testing.T, env *integrationEnv, token, bookingID string) bookingEnvelope {
	t.Helper()

	var resp bookingEnvelope
	doJSON(t, env, http.MethodPost, "/bookings/"+bookingID+"/cancel", token, nil, http.StatusOK, &resp)
	return resp
}

func listMyBookings(t *testing.T, env *integrationEnv, token string) bookingsEnvelope {
	t.Helper()

	var resp bookingsEnvelope
	doJSON(t, env, http.MethodGet, "/bookings/my", token, nil, http.StatusOK, &resp)
	return resp
}

func doJSON(t *testing.T, env *integrationEnv, method, path, token string, body any, wantStatus int, out any) {
	t.Helper()

	var payload *bytes.Reader
	if body == nil {
		payload = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		payload = bytes.NewReader(raw)
	}

	req, err := http.NewRequest(method, env.baseURL+path, payload)
	require.NoError(t, err)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := env.client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, wantStatus, resp.StatusCode)

	if out != nil {
		require.NoError(t, json.NewDecoder(resp.Body).Decode(out))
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

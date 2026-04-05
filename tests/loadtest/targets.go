package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

const (
	dummyLoginPath = "/dummyLogin"
	roomListPath   = "/rooms/list"
	slotListPath   = "/rooms/%s/slots/list?date=%s"
	userAgent      = "room-booking-loadtest/1.0"
)

type runtimeData struct {
	Token    string
	RoomIDs  []string
	UserPool []logicalUser
}

type logicalUser struct {
	ID    string
	Token string
}

type tokenResponse struct {
	Token string `json:"token"`
}

type roomsEnvelope struct {
	Rooms []struct {
		ID string `json:"id"`
	} `json:"rooms"`
}

type slotTargetGenerator struct {
	baseURL string
	dates   []string
	rooms   []string
	users   []logicalUser
	rng     *rand.Rand
	mu      sync.Mutex
	nextSeq uint64
}

func prepareRuntime(ctx context.Context, cfg Config) (runtimeData, error) {
	httpClient := &http.Client{Timeout: cfg.RequestTimeout}

	token := cfg.Token
	if token == "" {
		var err error
		token, err = fetchDummyToken(ctx, httpClient, cfg)
		if err != nil {
			return runtimeData{}, err
		}
	}

	roomIDs, err := fetchRoomIDs(ctx, httpClient, cfg, token)
	if err != nil {
		return runtimeData{}, err
	}
	if len(roomIDs) == 0 {
		return runtimeData{}, fmt.Errorf("room discovery returned zero rooms")
	}

	limit := cfg.Rooms
	if limit > len(roomIDs) {
		limit = len(roomIDs)
	}
	roomIDs = roomIDs[:limit]

	userPool := make([]logicalUser, 0, cfg.Users)
	for i := 0; i < cfg.Users; i++ {
		userPool = append(userPool, logicalUser{
			ID:    fmt.Sprintf("logical-user-%06d", i+1),
			Token: token,
		})
	}

	return runtimeData{
		Token:    token,
		RoomIDs:  roomIDs,
		UserPool: userPool,
	}, nil
}

func fetchDummyToken(ctx context.Context, client *http.Client, cfg Config) (string, error) {
	payload, err := json.Marshal(map[string]string{"role": cfg.DummyRole})
	if err != nil {
		return "", fmt.Errorf("marshal dummy login request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.BaseURL+dummyLoginPath, bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("create dummy login request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("call /dummyLogin: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("/dummyLogin returned status %s", resp.Status)
	}

	var tokenResp tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decode /dummyLogin response: %w", err)
	}
	if tokenResp.Token == "" {
		return "", fmt.Errorf("/dummyLogin returned empty token")
	}

	return tokenResp.Token, nil
}

func fetchRoomIDs(ctx context.Context, client *http.Client, cfg Config, token string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.BaseURL+roomListPath, nil)
	if err != nil {
		return nil, fmt.Errorf("create /rooms/list request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call /rooms/list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("/rooms/list returned status %s", resp.Status)
	}

	var envelope roomsEnvelope
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		return nil, fmt.Errorf("decode /rooms/list response: %w", err)
	}

	roomIDs := make([]string, 0, len(envelope.Rooms))
	for _, room := range envelope.Rooms {
		if room.ID == "" {
			continue
		}
		roomIDs = append(roomIDs, room.ID)
	}

	return roomIDs, nil
}

func newSlotTargeter(cfg Config, runtime runtimeData, now time.Time) (vegeta.Targeter, error) {
	dates := upcomingWeekdays(now.UTC(), cfg.RandomDays)
	if len(dates) == 0 {
		return nil, fmt.Errorf("no candidate weekdays generated for random-days=%d", cfg.RandomDays)
	}

	gen := &slotTargetGenerator{
		baseURL: cfg.BaseURL,
		dates:   dates,
		rooms:   append([]string(nil), runtime.RoomIDs...),
		users:   append([]logicalUser(nil), runtime.UserPool...),
		rng:     rand.New(rand.NewSource(cfg.Seed)),
	}

	return vegeta.Targeter(gen.next), nil
}

func (g *slotTargetGenerator) next(target *vegeta.Target) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	user := g.users[g.nextSeq%uint64(len(g.users))]
	roomID := g.rooms[g.rng.Intn(len(g.rooms))]
	date := g.dates[g.rng.Intn(len(g.dates))]
	g.nextSeq++

	target.Method = http.MethodGet
	target.URL = fmt.Sprintf(g.baseURL+slotListPath, roomID, date)
	target.Body = nil
	target.Header = http.Header{
		"Accept":          []string{"application/json"},
		"Authorization":   []string{"Bearer " + user.Token},
		"User-Agent":      []string{userAgent},
		"X-Loadtest-User": []string{user.ID},
		"X-Loadtest-Seq":  []string{strconv.FormatUint(g.nextSeq, 10)},
	}

	return nil
}

func upcomingWeekdays(now time.Time, horizonDays int) []string {
	dates := make([]string, 0, horizonDays)
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	for offset := 0; offset < horizonDays; offset++ {
		day := start.AddDate(0, 0, offset)
		switch day.Weekday() {
		case time.Saturday, time.Sunday:
			continue
		default:
			dates = append(dates, day.Format("2006-01-02"))
		}
	}

	return dates
}

func normalizeBaseURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/")
}

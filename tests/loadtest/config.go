package main

import (
	"errors"
	"flag"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultBaseURL             = "http://localhost:8080"
	defaultRPS                 = 100
	defaultDuration            = 30 * time.Second
	defaultWarmupRPS           = 20
	defaultWarmupDuration      = 10 * time.Second
	defaultRooms               = 50
	defaultUsers               = 1000
	defaultRandomDays          = 30
	defaultRequestTimeout      = 3 * time.Second
	defaultMaxConnections      = 512
	defaultWorkers             = 32
	defaultMaxWorkers          = 512
	defaultBurstFactor         = 1.0
	defaultBurstPeriod         = 15 * time.Second
	defaultSuccessRateTarget   = 0.999
	defaultP95LatencyThreshold = 200 * time.Millisecond
	defaultDummyRole           = "user"
	defaultReportDir           = "tests/loadtest/reports"
)

type Config struct {
	BaseURL             string
	RPS                 int
	Duration            time.Duration
	WarmupRPS           int
	WarmupDuration      time.Duration
	Rooms               int
	Users               int
	RandomDays          int
	RequestTimeout      time.Duration
	MaxConnections      int
	Workers             uint64
	MaxWorkers          uint64
	KeepAlive           bool
	BurstFactor         float64
	BurstPeriod         time.Duration
	SuccessRateTarget   float64
	P95LatencyThreshold time.Duration
	ReportDir           string
	JSONReportPath      string
	HistogramPath       string
	Token               string
	DummyRole           string
	Seed                int64
}

func ParseConfig(args []string, now time.Time) (Config, error) {
	fs := flag.NewFlagSet("loadtest", flag.ContinueOnError)

	cfg := Config{}
	fs.StringVar(&cfg.BaseURL, "base-url", defaultBaseURL, "base URL of the room booking service")
	fs.IntVar(&cfg.RPS, "rps", defaultRPS, "target requests per second during the main phase")
	fs.DurationVar(&cfg.Duration, "duration", defaultDuration, "duration of the main attack phase")
	fs.IntVar(&cfg.WarmupRPS, "warmup-rps", defaultWarmupRPS, "requests per second during warmup")
	fs.DurationVar(&cfg.WarmupDuration, "warmup-duration", defaultWarmupDuration, "duration of the warmup phase")
	fs.IntVar(&cfg.Rooms, "rooms", defaultRooms, "maximum number of rooms to include in the request pool")
	fs.IntVar(&cfg.Users, "users", defaultUsers, "number of logical users to simulate")
	fs.IntVar(&cfg.RandomDays, "random-days", defaultRandomDays, "random booking window in days ahead (weekdays only)")
	fs.DurationVar(&cfg.RequestTimeout, "timeout", defaultRequestTimeout, "HTTP request timeout")
	fs.IntVar(&cfg.MaxConnections, "max-connections", defaultMaxConnections, "maximum idle and open connections per host")
	fs.Uint64Var(&cfg.Workers, "workers", defaultWorkers, "initial number of Vegeta workers")
	fs.Uint64Var(&cfg.MaxWorkers, "max-workers", defaultMaxWorkers, "maximum number of Vegeta workers")
	fs.BoolVar(&cfg.KeepAlive, "keep-alive", true, "use HTTP keep-alive connections")
	fs.Float64Var(&cfg.BurstFactor, "burst-factor", defaultBurstFactor, "optional burst multiplier for sine pacing (1.0 disables burst, must be < 2.0)")
	fs.DurationVar(&cfg.BurstPeriod, "burst-period", defaultBurstPeriod, "burst sine-wave period")
	fs.Float64Var(&cfg.SuccessRateTarget, "success-target", defaultSuccessRateTarget, "minimum acceptable success rate in [0,1]")
	fs.DurationVar(&cfg.P95LatencyThreshold, "p95-threshold", defaultP95LatencyThreshold, "maximum acceptable p95 latency")
	fs.StringVar(&cfg.ReportDir, "report-dir", defaultReportDir, "directory for generated reports")
	fs.StringVar(&cfg.JSONReportPath, "json-report", "", "path to the JSON report output")
	fs.StringVar(&cfg.HistogramPath, "histogram-report", "", "path to the latency histogram output")
	fs.StringVar(&cfg.Token, "token", "", "pre-generated bearer token; if empty, the CLI calls /dummyLogin")
	fs.StringVar(&cfg.DummyRole, "dummy-role", defaultDummyRole, "role for /dummyLogin when token is not provided")
	fs.Int64Var(&cfg.Seed, "seed", now.UTC().UnixNano(), "random seed for reproducible request generation")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	cfg.BaseURL = strings.TrimRight(cfg.BaseURL, "/")

	stamp := now.UTC().Format("20060102-150405")
	if cfg.JSONReportPath == "" {
		cfg.JSONReportPath = filepath.Join(cfg.ReportDir, fmt.Sprintf("loadtest-%s.json", stamp))
	}
	if cfg.HistogramPath == "" {
		cfg.HistogramPath = filepath.Join(cfg.ReportDir, fmt.Sprintf("loadtest-%s.hist.txt", stamp))
	}

	return cfg, nil
}

func (c Config) Validate() error {
	switch {
	case c.BaseURL == "":
		return errors.New("base-url is required")
	case c.RPS <= 0:
		return errors.New("rps must be > 0")
	case c.Duration <= 0:
		return errors.New("duration must be > 0")
	case c.WarmupRPS < 0:
		return errors.New("warmup-rps must be >= 0")
	case c.WarmupDuration < 0:
		return errors.New("warmup-duration must be >= 0")
	case c.Rooms <= 0:
		return errors.New("rooms must be > 0")
	case c.Users <= 0:
		return errors.New("users must be > 0")
	case c.RandomDays <= 0:
		return errors.New("random-days must be > 0")
	case c.RequestTimeout <= 0:
		return errors.New("timeout must be > 0")
	case c.MaxConnections <= 0:
		return errors.New("max-connections must be > 0")
	case c.Workers == 0:
		return errors.New("workers must be > 0")
	case c.MaxWorkers == 0:
		return errors.New("max-workers must be > 0")
	case c.Workers > c.MaxWorkers:
		return errors.New("workers must be <= max-workers")
	case c.BurstFactor < 1.0 || c.BurstFactor >= 2.0:
		return errors.New("burst-factor must be in [1.0, 2.0)")
	case c.BurstPeriod <= 0:
		return errors.New("burst-period must be > 0")
	case c.SuccessRateTarget <= 0 || c.SuccessRateTarget > 1:
		return errors.New("success-target must be in (0,1]")
	case c.P95LatencyThreshold <= 0:
		return errors.New("p95-threshold must be > 0")
	case c.DummyRole != "user" && c.DummyRole != "admin":
		return errors.New("dummy-role must be either user or admin")
	default:
		return nil
	}
}

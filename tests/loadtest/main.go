package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

func main() {
	if err := run(os.Args[1:], time.Now()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, now time.Time) error {
	cfg, err := ParseConfig(args, now)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("parse config: %w", err)
	}
	cfg.BaseURL = normalizeBaseURL(cfg.BaseURL)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	runtime, err := prepareRuntime(ctx, cfg)
	if err != nil {
		return fmt.Errorf("prepare runtime: %w", err)
	}

	targeter, err := newSlotTargeter(cfg, runtime, now)
	if err != nil {
		return fmt.Errorf("build targeter: %w", err)
	}

	var warmupSummary *phaseSummary
	if cfg.WarmupDuration > 0 && cfg.WarmupRPS > 0 {
		fmt.Printf("Running warmup: %d rps for %s\n", cfg.WarmupRPS, cfg.WarmupDuration)
		attacker := newAttacker(cfg)
		warmupMetrics, err := executePhase(ctx, attacker, targeter, buildPacer(cfg, cfg.WarmupRPS), cfg.WarmupDuration, "warmup", false)
		if err != nil && !errors.Is(err, context.Canceled) {
			return fmt.Errorf("warmup failed: %w", err)
		}
		summary := summarizePhase("warmup", cfg.WarmupDuration, cfg.WarmupRPS, warmupMetrics)
		warmupSummary = &summary
	}

	fmt.Printf("Running main attack: %d rps for %s against %d rooms with %d logical users\n",
		cfg.RPS, cfg.Duration, len(runtime.RoomIDs), len(runtime.UserPool))
	attacker := newAttacker(cfg)
	mainMetrics, err := executePhase(ctx, attacker, targeter, buildPacer(cfg, cfg.RPS), cfg.Duration, "slots-list", true)
	if err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("main attack failed: %w", err)
	}

	mainSummary := summarizePhase("main", cfg.Duration, cfg.RPS, mainMetrics)
	payload := reportPayload{
		GeneratedAt: now.UTC(),
		Config:      cfg,
		Runtime: runtimeReport{
			Rooms: len(runtime.RoomIDs),
			Users: len(runtime.UserPool),
		},
		Warmup: warmupSummary,
		Main:   mainSummary,
		SLA:    evaluateSLA(cfg, mainSummary),
	}

	if err := printConsoleReport(mainMetrics, payload); err != nil {
		return err
	}
	if err := writeJSONReport(cfg.JSONReportPath, payload); err != nil {
		return err
	}
	if err := writeHistogramReport(cfg.HistogramPath, mainMetrics.Histogram); err != nil {
		return err
	}

	fmt.Printf("JSON report: %s\n", cfg.JSONReportPath)
	fmt.Printf("Histogram report: %s\n", cfg.HistogramPath)

	if errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("load test interrupted")
	}
	if !payload.SLA.Passed {
		return fmt.Errorf("SLA failed: success=%.3f%% p95=%s", mainSummary.SuccessRate*100, mainSummary.P95Latency)
	}

	return nil
}

func newAttacker(cfg Config) *vegeta.Attacker {
	return vegeta.NewAttacker(
		vegeta.KeepAlive(cfg.KeepAlive),
		vegeta.Connections(cfg.MaxConnections),
		vegeta.MaxConnections(cfg.MaxConnections),
		vegeta.Timeout(cfg.RequestTimeout),
		vegeta.Workers(cfg.Workers),
		vegeta.MaxWorkers(cfg.MaxWorkers),
	)
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	vegeta "github.com/tsenart/vegeta/v12/lib"
)

type phaseSummary struct {
	Name         string         `json:"name"`
	Duration     time.Duration  `json:"duration"`
	TargetRPS    int            `json:"target_rps"`
	ActualRPS    float64        `json:"actual_rps"`
	SuccessRate  float64        `json:"success_rate"`
	FailureRate  float64        `json:"failure_rate"`
	P50Latency   time.Duration  `json:"p50_latency"`
	P95Latency   time.Duration  `json:"p95_latency"`
	P99Latency   time.Duration  `json:"p99_latency"`
	RequestCount uint64         `json:"request_count"`
	StatusCodes  map[string]int `json:"status_codes"`
	Errors       []string       `json:"errors,omitempty"`
}

type reportPayload struct {
	GeneratedAt time.Time     `json:"generated_at"`
	Config      Config        `json:"config"`
	Runtime     runtimeReport `json:"runtime"`
	Warmup      *phaseSummary `json:"warmup,omitempty"`
	Main        phaseSummary  `json:"main"`
	SLA         slaReport     `json:"sla"`
}

type runtimeReport struct {
	Rooms int `json:"rooms"`
	Users int `json:"users"`
}

type slaReport struct {
	SuccessRateTarget float64       `json:"success_rate_target"`
	P95Threshold      time.Duration `json:"p95_threshold"`
	SuccessRateOK     bool          `json:"success_rate_ok"`
	P95LatencyOK      bool          `json:"p95_latency_ok"`
	Passed            bool          `json:"passed"`
}

func executePhase(
	ctx context.Context,
	attacker *vegeta.Attacker,
	targeter vegeta.Targeter,
	pacer vegeta.Pacer,
	duration time.Duration,
	name string,
	collectHistogram bool,
) (vegeta.Metrics, error) {
	var metrics vegeta.Metrics
	if collectHistogram {
		metrics.Histogram = &vegeta.Histogram{Buckets: defaultLatencyBuckets()}
	}

	results := attacker.Attack(targeter, pacer, duration, name)

	stopDone := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			attacker.Stop()
		case <-stopDone:
		}
	}()

	for result := range results {
		metrics.Add(result)
	}
	close(stopDone)

	metrics.Close()

	if err := ctx.Err(); err != nil {
		return metrics, err
	}

	return metrics, nil
}

func buildPacer(cfg Config, rps int) vegeta.Pacer {
	if cfg.BurstFactor == 1.0 {
		return vegeta.Rate{Freq: rps, Per: time.Second}
	}

	amp := int(float64(rps) * (cfg.BurstFactor - 1.0))
	if amp < 1 {
		amp = 1
	}

	return vegeta.SinePacer{
		Period:  cfg.BurstPeriod,
		Mean:    vegeta.Rate{Freq: rps, Per: time.Second},
		Amp:     vegeta.Rate{Freq: amp, Per: time.Second},
		StartAt: vegeta.MeanUp,
	}
}

func summarizePhase(name string, duration time.Duration, targetRPS int, metrics vegeta.Metrics) phaseSummary {
	return phaseSummary{
		Name:         name,
		Duration:     duration,
		TargetRPS:    targetRPS,
		ActualRPS:    metrics.Rate,
		SuccessRate:  metrics.Success,
		FailureRate:  1 - metrics.Success,
		P50Latency:   metrics.Latencies.P50,
		P95Latency:   metrics.Latencies.P95,
		P99Latency:   metrics.Latencies.P99,
		RequestCount: metrics.Requests,
		StatusCodes:  metrics.StatusCodes,
		Errors:       metrics.Errors,
	}
}

func evaluateSLA(cfg Config, main phaseSummary) slaReport {
	successOK := main.SuccessRate >= cfg.SuccessRateTarget
	p95OK := main.P95Latency <= cfg.P95LatencyThreshold

	return slaReport{
		SuccessRateTarget: cfg.SuccessRateTarget,
		P95Threshold:      cfg.P95LatencyThreshold,
		SuccessRateOK:     successOK,
		P95LatencyOK:      p95OK,
		Passed:            successOK && p95OK,
	}
}

func printConsoleReport(mainMetrics vegeta.Metrics, payload reportPayload) error {
	fmt.Println("=== Load Test Summary ===")
	if payload.Warmup != nil {
		fmt.Printf("warmup: target=%d rps duration=%s requests=%d success=%.3f%% p95=%s\n",
			payload.Warmup.TargetRPS,
			payload.Warmup.Duration,
			payload.Warmup.RequestCount,
			payload.Warmup.SuccessRate*100,
			payload.Warmup.P95Latency,
		)
	}

	var text bytes.Buffer
	if err := vegeta.NewTextReporter(&mainMetrics)(&text); err != nil {
		return fmt.Errorf("render vegeta text report: %w", err)
	}

	fmt.Println(text.String())
	fmt.Printf("SLA success rate >= %.3f%%: %t\n", payload.SLA.SuccessRateTarget*100, payload.SLA.SuccessRateOK)
	fmt.Printf("SLA p95 <= %s: %t\n", payload.SLA.P95Threshold, payload.SLA.P95LatencyOK)
	fmt.Printf("Overall verdict: %t\n", payload.SLA.Passed)

	return nil
}

func writeJSONReport(path string, payload reportPayload) error {
	if err := ensureParentDir(path); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create JSON report: %w", err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	if err := enc.Encode(payload); err != nil {
		return fmt.Errorf("encode JSON report: %w", err)
	}

	return nil
}

func writeHistogramReport(path string, histogram *vegeta.Histogram) error {
	if histogram == nil {
		return nil
	}
	if err := ensureParentDir(path); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create histogram report: %w", err)
	}
	defer file.Close()

	if err := vegeta.NewHistogramReporter(histogram)(file); err != nil {
		return fmt.Errorf("encode histogram report: %w", err)
	}

	return nil
}

func ensureParentDir(path string) error {
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create report directory: %w", err)
	}
	return nil
}

func defaultLatencyBuckets() vegeta.Buckets {
	return vegeta.Buckets{
		0,
		25 * time.Millisecond,
		50 * time.Millisecond,
		75 * time.Millisecond,
		100 * time.Millisecond,
		150 * time.Millisecond,
		200 * time.Millisecond,
		300 * time.Millisecond,
		500 * time.Millisecond,
		750 * time.Millisecond,
		1 * time.Second,
		2 * time.Second,
	}
}

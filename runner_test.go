package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseArgs(t *testing.T) {
	cfg, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "4", "--", "sh", "-c", "cat"})
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.jobsPath != "jobs.jsonl" {
		t.Fatalf("jobs path = %q", cfg.jobsPath)
	}
	if cfg.concurrency != 4 {
		t.Fatalf("concurrency = %d", cfg.concurrency)
	}
	if len(cfg.command) != 3 || cfg.command[0] != "sh" {
		t.Fatalf("command = %#v", cfg.command)
	}
}

func TestParseArgsRejectsBadConcurrency(t *testing.T) {
	_, err := parseArgs([]string{"jobs.jsonl", "--concurrency", "0", "--", "sh"})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestReadJobsSkipsBlankLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.jsonl")
	content := `
{"id":"alpha"}

{"value":1}
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err := ReadJobs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d jobs", len(jobs))
	}
	if jobs[0].ID != "alpha" || jobs[1].ID != "line-4" {
		t.Fatalf("ids = %q, %q", jobs[0].ID, jobs[1].ID)
	}
}

func TestReadJobsAllowsLongLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.jsonl")
	payload := strings.Repeat("x", 200_000)
	content := fmt.Sprintf(`
{"id":"long","payload":%q}
`, payload)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs, err := ReadJobs(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 1 || jobs[0].ID != "long" {
		t.Fatalf("jobs = %#v", jobs)
	}
}

func TestRunJobsExecutesEveryJob(t *testing.T) {
	jobs := []Job{
		{ID: "a", Line: 1, Raw: []byte("{}\n")},
		{ID: "b", Line: 2, Raw: []byte("{}\n")},
		{ID: "c", Line: 3, Raw: []byte("{}\n")},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	results := RunJobs(ctx, jobs, []string{"sh", "-c", `cat >/dev/null; printf '%s' "$BATCHRUN_JOB_ID"`}, 2)
	if len(results) != 3 {
		t.Fatalf("got %d results", len(results))
	}
	for _, result := range results {
		if result.Err != nil {
			t.Fatalf("%s failed: %v", result.Job.ID, result.Err)
		}
		if string(result.Stdout) != result.Job.ID {
			t.Fatalf("%s stdout = %q", result.Job.ID, result.Stdout)
		}
	}
}

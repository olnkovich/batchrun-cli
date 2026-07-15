package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"sync"
	"time"
)

type Job struct {
	ID   string
	Line int
	Raw  []byte
}

type Result struct {
	Job      Job
	Duration time.Duration
	Stdout   []byte
	Stderr   []byte
	Err      error
}

func ReadJobs(path string) ([]Job, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	var jobs []Job
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		raw := append([]byte(nil), scanner.Bytes()...)
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 {
			continue
		}
		var meta struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(trimmed, &meta); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, lineNo, err)
		}
		id := meta.ID
		if id == "" {
			id = fmt.Sprintf("line-%d", lineNo)
		}
		jobs = append(jobs, Job{ID: id, Line: lineNo, Raw: append(raw, '\n')})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return jobs, nil
}

func RunJobs(ctx context.Context, jobs []Job, command []string, concurrency int) []Result {
	if concurrency < 1 {
		concurrency = 1
	}
	if len(jobs) == 0 {
		return nil
	}

	jobCh := make(chan Job)
	resultCh := make(chan Result)
	var workers sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for job := range jobCh {
				resultCh <- executeJob(ctx, job, command)
			}
		}()
	}
	go func() {
		for _, job := range jobs {
			jobCh <- job
		}
		close(jobCh)
	}()
	go func() {
		workers.Wait()
		close(resultCh)
	}()

	results := make([]Result, 0, len(jobs))
	for result := range resultCh {
		results = append(results, result)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Job.Line < results[j].Job.Line
	})
	return results
}

func executeJob(ctx context.Context, job Job, command []string) Result {
	start := time.Now()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdin = bytes.NewReader(job.Raw)
	cmd.Env = append(os.Environ(), "BATCHRUN_JOB_ID="+job.ID, fmt.Sprintf("BATCHRUN_JOB_LINE=%d", job.Line))
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return Result{
		Job:      job,
		Duration: time.Since(start),
		Stdout:   stdout.Bytes(),
		Stderr:   stderr.Bytes(),
		Err:      err,
	}
}

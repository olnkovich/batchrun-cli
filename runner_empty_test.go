package main

import (
	"context"
	"testing"
)

func TestRunJobsEmptyBatch(t *testing.T) {
	results := RunJobs(context.Background(), nil, []string{"sh"}, 4)
	if len(results) != 0 {
		t.Fatalf("got %d results", len(results))
	}
}

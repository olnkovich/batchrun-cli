package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	jobsPath    string
	concurrency int
	command     []string
}

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "batchrun: %v\n", err)
		return 2
	}
	jobs, err := ReadJobs(cfg.jobsPath)
	if err != nil {
		fmt.Fprintf(stderr, "batchrun: %v\n", err)
		return 2
	}
	results := RunJobs(context.Background(), jobs, cfg.command, cfg.concurrency)
	failed := 0
	for _, result := range results {
		if result.Err != nil {
			failed++
			fmt.Fprintf(stderr, "fail %s %v\n", result.Job.ID, result.Err)
			if len(result.Stderr) > 0 {
				fmt.Fprintf(stderr, "%s", result.Stderr)
				if result.Stderr[len(result.Stderr)-1] != '\n' {
					fmt.Fprintln(stderr)
				}
			}
			continue
		}
		fmt.Fprintf(stdout, "ok %s %s\n", result.Job.ID, result.Duration.Round(time.Millisecond))
	}
	if failed > 0 {
		return 1
	}
	return 0
}

func parseArgs(args []string) (config, error) {
	cfg := config{concurrency: 1}
	i := 0
	for i < len(args) {
		arg := args[i]
		if arg == "--" {
			i++
			break
		}
		switch {
		case arg == "--concurrency" || arg == "-c":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("%s needs a value", arg)
			}
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 1 {
				return cfg, fmt.Errorf("%s must be a positive integer", arg)
			}
			cfg.concurrency = n
			i++
		case strings.HasPrefix(arg, "--concurrency="):
			raw := strings.TrimPrefix(arg, "--concurrency=")
			n, err := strconv.Atoi(raw)
			if err != nil || n < 1 {
				return cfg, fmt.Errorf("--concurrency must be a positive integer")
			}
			cfg.concurrency = n
			i++
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown flag %q", arg)
		default:
			if cfg.jobsPath != "" {
				return cfg, fmt.Errorf("unexpected argument %q", arg)
			}
			cfg.jobsPath = arg
			i++
		}
	}
	if cfg.jobsPath == "" {
		return cfg, fmt.Errorf("missing jobs file")
	}
	if i >= len(args) {
		return cfg, fmt.Errorf("missing command after --")
	}
	cfg.command = append([]string(nil), args[i:]...)
	return cfg, nil
}

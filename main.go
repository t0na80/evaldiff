package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const usageText = `usage: evaldiff <base.json> <new.json> [--threshold N] [--json] [--fail-on-regression]

Compare two evaluation runs and report regressed cases.`

var errHelp = errors.New("help requested")
var errRegression = errors.New("regressions detected")

type options struct {
	basePath         string
	newPath          string
	threshold        float64
	asJSON           bool
	failOnRegression bool
}

func parseArgs(args []string) (options, error) {
	opts := options{threshold: 0.02}
	positional := make([]string, 0, 2)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			opts.asJSON = true
		case arg == "--fail-on-regression":
			opts.failOnRegression = true
		case arg == "--threshold":
			if i+1 >= len(args) {
				return opts, errors.New("missing value for --threshold")
			}
			i++
			value, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return opts, fmt.Errorf("invalid threshold %q: %w", args[i], err)
			}
			opts.threshold = value
		case strings.HasPrefix(arg, "--threshold="):
			raw := strings.TrimPrefix(arg, "--threshold=")
			value, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return opts, fmt.Errorf("invalid threshold %q: %w", raw, err)
			}
			opts.threshold = value
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 2 {
		return opts, errors.New("expected base and new run paths")
	}
	if opts.threshold < 0 {
		return opts, errors.New("threshold must be non-negative")
	}
	opts.basePath = positional[0]
	opts.newPath = positional[1]
	return opts, nil
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, errHelp) {
			fmt.Fprintln(os.Stdout, usageText)
			return
		}
		fmt.Fprintln(os.Stderr, "evaldiff:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	opts, err := parseArgs(args)
	if err != nil {
		return err
	}
	base, err := LoadRun(opts.basePath)
	if err != nil {
		return fmt.Errorf("load base: %w", err)
	}
	fresh, err := LoadRun(opts.newPath)
	if err != nil {
		return fmt.Errorf("load new: %w", err)
	}
	report := Compare(base, fresh, opts.threshold)
	if opts.asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return err
		}
	} else if err := WriteText(stdout, report); err != nil {
		return err
	}
	if opts.failOnRegression && report.HasRegression() {
		return errRegression
	}
	return nil
}

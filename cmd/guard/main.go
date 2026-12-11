package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/guard"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/config"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/manifest"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/registry"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/report"
	"github.com/correspondenceadg-cmyk/Sentry-Protocol/internal/score"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "version", "-v", "--version":
		fmt.Printf("guard %s %s/%s %s\n", version, runtime.GOOS, runtime.GOARCH, runtime.Version())
	case "help", "-h", "--help":
		usage()
	case "audit":
		if err := runAudit(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "guard audit:", err)
			os.Exit(2)
		}
	default:
		fmt.Fprintf(os.Stderr, "guard: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func runAudit(args []string) error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	base := fs.String("base", "", "base package.json path")
	head := fs.String("head", "package.json", "head package.json path")
	ageDays := fs.Int("age-days", 30, "age threshold in days")
	minDownloads := fs.Int64("min-downloads", 1000, "weekly download floor")
	failOn := fs.String("fail-on", "none", "none, high, or critical")
	configPath := fs.String("config", ".slopsquat.json", "config file path")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := config.Default()
	if _, err := os.Stat(*configPath); err == nil {
		if c, err := config.Load(*configPath); err != nil {
			fmt.Fprintln(os.Stderr, "guard audit: config:", err)
		} else {
			cfg = c
		}
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "fail-on":
			cfg.FailOn = *failOn
		case "age-days":
			cfg.AgeDays = *ageDays
		case "min-downloads":
			cfg.MinWeeklyDownloads = *minDownloads
		}
	})

	var bm *manifest.Manifest
	if *base != "" {
		if f, err := os.Open(*base); err == nil {
			m, perr := manifest.ParsePackageJSON(f, *base)
			f.Close()
			if perr == nil {
				bm = m
			} else {
				fmt.Fprintln(os.Stderr, "guard audit: base:", perr)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}

	f, err := os.Open(*head)
	if err != nil {
		return err
	}
	defer f.Close()
	hm, err := manifest.ParsePackageJSON(f, *head)
	if err != nil {
		return err
	}

	var ignores []string
	for _, ig := range cfg.Ignore {
		ignores = append(ignores, ig.Name)
	}
	res := guard.Audit(context.Background(), guard.Options{
		Fetcher:      registry.New(),
		Base:         bm,
		Head:         hm,
		AgeDays:      cfg.AgeDays,
		MinDownloads: cfg.MinWeeklyDownloads,
		Ignore:       ignores,
	})
	for _, w := range res.Warnings {
		fmt.Fprintln(os.Stderr, "guard audit: warning:", w)
	}
	fmt.Print(report.Comment(res.Verdict, res.Rows))
	if shouldBlock(cfg.FailOn, res.MaxSeverity) {
		os.Exit(1)
	}
	return nil
}

func shouldBlock(failOn string, max score.Severity) bool {
	switch failOn {
	case "critical":
		return max >= score.SeverityCritical
	case "high":
		return max >= score.SeverityHigh
	}
	return false
}

func usage() {
	fmt.Fprint(os.Stderr, `usage: guard <command>

  audit     audit dependencies changed in a pull request
  version   print version and platform
  help      print this message
`)
}

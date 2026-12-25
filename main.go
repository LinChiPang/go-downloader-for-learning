package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func parseFlag() Config {
	urlPtr := flag.String("url", "", "target URL")
	outputPtr := flag.String("o", "output.bin", "output file path")
	timeoutPtr := flag.Duration("timeout", time.Minute, "download timeout")
	flag.Parse()

	if *urlPtr == "" {
		fmt.Fprintln(os.Stderr, "error: -url is required")
		flag.Usage()
		os.Exit(1)
	}

	return Config{
		URL:     *urlPtr,
		Output:  *outputPtr,
		Timeout: *timeoutPtr,
	}
}

func main() {
	config := parseFlag()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	ctx, cancel := context.WithTimeout(sigCtx, config.Timeout)
	defer cancel()

	downloader := NewDownloader(config)
	if err := downloader.Run(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			fmt.Fprintf(os.Stderr, "\nDownload cancel by user.\n")
			os.Exit(130)
		}
		if errors.Is(err, context.DeadlineExceeded) {
			fmt.Fprintf(os.Stderr, "\nDownload timed out after %v.\n", config.Timeout)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "\nDownload failed: %v\n", err)
		os.Exit(1)
	}
}

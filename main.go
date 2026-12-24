package main

import (
	"context"
	"flag"
	"fmt"
	"os"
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
	downloader := NewDownloader(config)
	if err := downloader.Run(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "download failed: %v\n", err)
		os.Exit(1)
	}
}

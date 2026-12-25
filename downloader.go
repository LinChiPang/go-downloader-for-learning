package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Config struct {
	URL     string
	Output  string
	Timeout time.Duration
}

type Downloader struct {
	config Config
	client *http.Client
}

func NewDownloader(c Config) *Downloader {
	return &Downloader{
		config: c,
		client: &http.Client{},
	}
}

func (d *Downloader) Run(ctx context.Context) error {
	return d.downloadSingle(ctx)
}

func (d *Downloader) downloadSingle(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.config.URL, nil)
	if err != nil {
		return fmt.Errorf("create request failed: %w", err)
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("http request failed: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	tmpPath := d.config.Output + ".part"
	file, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("create temp file failed: %w", err)
	}

	success := false
	defer func() {
		if !success {
			_ = file.Close()
			_ = os.Remove(tmpPath)
		}
	}()

	written, err := io.Copy(file, resp.Body)
	if err != nil {
		return fmt.Errorf("copy data failed: %w", err)
	}

	if err := file.Close(); err != nil {
		return fmt.Errorf("Close temp file failed: %w", err)
	}
	if err := os.Rename(tmpPath, d.config.Output); err != nil {
		return fmt.Errorf("Rename temp file failed: %w", err)
	}

	success = true
	fmt.Printf("Successfully written %d bytes to %s\n", written, d.config.Output)
	return nil
}

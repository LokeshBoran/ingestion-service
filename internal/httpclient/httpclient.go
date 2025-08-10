package httpclient

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	backoff "github.com/cenkalti/backoff/v4"
)

type Config struct {
	MaxRetries    int
	BackoffFactor time.Duration
	BackoffMax    time.Duration
	Timeout       time.Duration
}

type Client struct {
	httpClient *http.Client
	cfg        Config
}

func New(cfg Config) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: cfg.Timeout},
		cfg:        cfg,
	}
}

func (c *Client) Get(ctx context.Context, url string) ([]byte, error) {
	var result []byte
	operation := func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			// Do not retry on client errors
			return backoff.Permanent(fmt.Errorf("unexpected status: %d", resp.StatusCode))
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return fmt.Errorf("unexpected status: %d", resp.StatusCode)
		}
		body, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		result = body
		return nil
	}

	b := backoff.NewExponentialBackOff()
	b.InitialInterval = c.cfg.BackoffFactor
	b.MaxInterval = c.cfg.BackoffMax
	b.MaxElapsedTime = time.Duration(c.cfg.MaxRetries) * c.cfg.BackoffMax
	err := backoff.Retry(operation, backoff.WithContext(b, ctx))
	if err != nil {
		return nil, err
	}
	return result, nil
}

type HTTPGetter interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

package outgoing

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"simple_project/internal/dto"
	util "simple_project/internal/util"
	"time"
)

type ExternalMockoonService struct {
	http    *http.Client
	baseURL string
}

func NewExternalMockoonService(http *http.Client, baseURL string) *ExternalMockoonService {
	return &ExternalMockoonService{http: http, baseURL: baseURL}
}

func (es *ExternalMockoonService) MakeGetRequest(ctx context.Context, url string) (*dto.MockoonGetResponse, error) {

	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
	}

	const maxAttempts = 3
	return es.doGetWithRetry(ctx, url, maxAttempts)
}

func (es *ExternalMockoonService) MakePostRequest(ctx context.Context, url string, body io.Reader) (*dto.MockoonPostResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, es.baseURL+url, body)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := es.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		limited := io.LimitReader(resp.Body, 4<<10) // 4KB
		body, _ := io.ReadAll(limited)
		return nil, fmt.Errorf("bad status: %d, body: %s", resp.StatusCode, body)
	}

	var result dto.MockoonPostResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &result, nil
}

func (es *ExternalMockoonService) doGetWithRetry(ctx context.Context, url string, attempts int) (*dto.MockoonGetResponse, error) {
	var lastErr error
	baseDelay := 100 * time.Millisecond

	for i := 0; i < attempts; i++ {
		result, err := es.makeGetOnce(ctx, url)
		if err == nil {
			return result, nil
		}

		if !util.IsRetryableError(err) {
			return nil, err
		}

		lastErr = err

		// если контекст уже отменён — выходим
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// exponential backoff + jitter
		delay := baseDelay * time.Duration(1<<i)
		jitter := time.Duration(rand.Int63n(int64(delay / 2)))
		sleep := delay + jitter

		timer := time.NewTimer(sleep)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	return nil, fmt.Errorf("get failed after %d attempts: %w", attempts, lastErr)
}

func (es *ExternalMockoonService) makeGetOnce(ctx context.Context, url string) (*dto.MockoonGetResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, es.baseURL+url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	resp, err := es.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return nil, fmt.Errorf("server error %d", resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		limited := io.LimitReader(resp.Body, 4<<10)
		body, _ := io.ReadAll(limited)
		return nil, fmt.Errorf("bad status: %d, body: %s", resp.StatusCode, body)
	}

	resp.Body = io.NopCloser(io.LimitReader(resp.Body, 1<<20))

	var result dto.MockoonGetResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &result, nil
}

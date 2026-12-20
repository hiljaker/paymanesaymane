package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

type apiClient struct {
	base string
	http *http.Client
}

func (c *apiClient) do(method, path string, body any) ([]byte, int, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(context.Background(), method, c.base+path, reader)
	if err != nil {
		return nil, 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	content, err := io.ReadAll(resp.Body)
	return content, resp.StatusCode, err
}

func pct(sorted []int64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	return float64(sorted[(len(sorted)-1)*p/100]) / 1e6
}

func main() {
	base := flag.String("base", os.Getenv("LOAD_BASE_URL"), "base URL API")
	seedCount := flag.Int("seed", 300, "expense dataset sintetis")
	requests := flag.Int("requests", 150, "request terukur per endpoint")
	concurrency := flag.Int("concurrency", 8, "worker parallel")
	flag.Parse()
	if *base == "" {
		*base = "http://localhost:8080"
	}
	jar, _ := cookiejar.New(nil)
	c := &apiClient{base: *base, http: &http.Client{Jar: jar, Timeout: 20 * time.Second}}
	email := "load-" + uuid.NewString() + "@example.test"
	password := "password-load-123"
	try := func(label, method, path string, body any, want int) []byte {
		content, status, err := c.do(method, path, body)
		if err != nil || status != want {
			fmt.Fprintf(os.Stderr, "%s gagal: status=%d err=%v body=%s\n", label, status, err, content)
			os.Exit(1)
		}
		return content
	}
	try("register", http.MethodPost, "/api/v1/auth/register", map[string]string{"email": email, "password": password}, http.StatusCreated)
	try("login", http.MethodPost, "/api/v1/auth/login", map[string]string{"email": email, "password": password}, http.StatusOK)
	budgetBody := try("budget", http.MethodPost, "/api/v1/budgets", map[string]any{
		"name": "Load Dataset", "amount": 100_000_000, "startDate": "2026-01-01", "endDate": "2027-01-01",
		"activeDays": map[string]any{"type": "EVERY_DAY"}, "allocationMode": "CARRY_FORWARD",
	}, http.StatusCreated)
	var env struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(budgetBody, &env)
	budgetID := env.Data.ID

	startSeed := time.Now()
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range *concurrency {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				month := (i%365)/28 + 1
				day := (i % 28) + 1
				try("seed", http.MethodPost, "/api/v1/budgets/"+budgetID+"/expenses", map[string]any{
					"amount": 10_000 + i, "occurredOn": fmt.Sprintf("2026-%02d-%02d", month, day),
					"category": "Food", "note": "load", "referenceDate": "2026-12-20",
				}, http.StatusCreated)
			}
		}()
	}
	for i := 0; i < *seedCount; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	seedDuration := time.Since(startSeed)

	measure := func(fn func(i int)) map[string]any {
		latencies := make([]int64, 0, *requests)
		var mu sync.Mutex
		jobs := make(chan int)
		var wg sync.WaitGroup
		start := time.Now()
		for range *concurrency {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for i := range jobs {
					begin := time.Now()
					fn(i)
					mu.Lock()
					latencies = append(latencies, time.Since(begin).Nanoseconds())
					mu.Unlock()
				}
			}()
		}
		for i := 0; i < *requests; i++ {
			jobs <- i
		}
		close(jobs)
		wg.Wait()
		elapsed := time.Since(start)
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		return map[string]any{
			"requests": *requests, "concurrency": *concurrency, "elapsed_s": elapsed.Seconds(),
			"rps": float64(*requests) / elapsed.Seconds(), "p50_ms": pct(latencies, 50),
			"p95_ms": pct(latencies, 95), "p99_ms": pct(latencies, 99),
		}
	}
	stateMetrics := measure(func(_ int) {
		try("state", http.MethodGet, "/api/v1/budgets/"+budgetID+"/state?date=2026-12-20", nil, http.StatusOK)
	})
	writeMetrics := measure(func(i int) {
		try("expense", http.MethodPost, "/api/v1/budgets/"+budgetID+"/expenses", map[string]any{
			"amount": 5_000 + i, "occurredOn": "2026-12-20", "category": "Food", "note": "write", "referenceDate": "2026-12-20",
		}, http.StatusCreated)
	})
	_, _, _ = c.do(http.MethodDelete, "/api/v1/me", map[string]string{"password": password})
	summary := map[string]any{
		"dataset_expenses": *seedCount, "seed_seconds": seedDuration.Seconds(),
		"state_read": stateMetrics, "expense_write": writeMetrics,
	}
	encoded, _ := json.MarshalIndent(summary, "", "  ")
	fmt.Println(string(encoded))
}

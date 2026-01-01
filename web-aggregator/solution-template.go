// Package challenge11 contains the solution for Challenge 11.
package challenge11

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/html"
	"golang.org/x/time/rate"
)

// ContentFetcher defines an interface for fetching content from URLs
type ContentFetcher interface {
	Fetch(ctx context.Context, url string) ([]byte, error)
}

// ContentProcessor defines an interface for processing raw content
type ContentProcessor interface {
	Process(ctx context.Context, content []byte) (ProcessedData, error)
}

// ProcessedData represents structured data extracted from raw content
type ProcessedData struct {
	Title       string
	Description string
	Keywords    []string
	Timestamp   time.Time
	Source      string
}

// ContentAggregator manages the concurrent fetching and processing of content
type ContentAggregator struct {
	Fetcher      ContentFetcher
	Processor    ContentProcessor
	WorkerCount  int
	wg           sync.WaitGroup
	limiter      *rate.Limiter
	shutdown     chan struct{}
	shutdownOnce sync.Once
}

// NewContentAggregator creates a new ContentAggregator with the specified configuration
func NewContentAggregator(
	fetcher ContentFetcher,
	processor ContentProcessor,
	workerCount int,
	requestsPerSecond int,
) *ContentAggregator {
	if fetcher == nil || processor == nil || workerCount <= 0 || requestsPerSecond <= 0 {
		return nil
	}
	return &ContentAggregator{
		Fetcher:     fetcher,
		Processor:   processor,
		WorkerCount: workerCount,
		wg:          sync.WaitGroup{},
		limiter:     rate.NewLimiter(rate.Limit(requestsPerSecond), workerCount),
		shutdown:    make(chan struct{}),
	}
}

// FetchAndProcess concurrently fetches and processes content from multiple URLs
func (ca *ContentAggregator) FetchAndProcess(
	ctx context.Context,
	urls []string,
) ([]ProcessedData, error) {
	if len(urls) == 0 {
		return []ProcessedData{}, nil
	}
	results, errs := ca.fanOut(ctx, urls)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return results, nil
}

// Shutdown performs cleanup and ensures all resources are properly released
func (ca *ContentAggregator) Shutdown() error {
	ca.shutdownOnce.Do(func() {
		close(ca.shutdown)
		ca.wg.Wait()
	})
	return nil
}

// workerPool implements a worker pool pattern for processing content
func (ca *ContentAggregator) workerPool(
	ctx context.Context,
	jobs <-chan string,
	results chan<- ProcessedData,
	errs chan<- error,
) {
	for i := 0; i < ca.WorkerCount; i++ {
		ca.wg.Add(1)
		go func() {
			defer ca.wg.Done()

			for {
				select {
				case url, ok := <-jobs:
					if !ok {
						return
					}

					if ca.limiter != nil {
						if err := ca.limiter.Wait(ctx); err != nil {
							errs <- err
							continue
						}
					}

					content, err := ca.Fetcher.Fetch(ctx, url)
					if err != nil {
						errs <- err
						continue
					}

					data, err := ca.Processor.Process(ctx, content)
					if err != nil {
						errs <- err
						continue
					}

					data.Source = url
					results <- data
				case <-ctx.Done():
					return
				}
			}
		}()
	}
}

// fanOut implements a fan-out, fan-in pattern for processing multiple items concurrently
func (ca *ContentAggregator) fanOut(ctx context.Context, urls []string) ([]ProcessedData, []error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan string, len(urls))
	resultsCh := make(chan ProcessedData, len(urls))
	errsCh := make(chan error, len(urls))

	ca.workerPool(ctx, jobs, resultsCh, errsCh)

	go func() {
		defer close(jobs)
		for _, url := range urls {
			select {
			case jobs <- url:
			case <-ctx.Done():
				return
			}
		}
	}()

	results := make([]ProcessedData, 0, len(urls))
	var errs []error

	done := make(chan struct{})
	go func() {
		defer close(done)
		for range urls {
			select {
			case result, ok := <-resultsCh:
				if ok {
					results = append(results, result)
				}
			case err, ok := <-errsCh:
				if ok {
					errs = append(errs, err)
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	select {
	case <-done:
		return results, errs
	case <-ca.shutdown:
		return nil, []error{errors.New("Shutdown issued")}
	case <-ctx.Done():
		return nil, []error{ctx.Err()}
	}
}

// HTTPFetcher is a simple implementation of ContentFetcher that uses HTTP
type HTTPFetcher struct {
	Client *http.Client
}

func NewHTTPFetcher() *HTTPFetcher {
	return &HTTPFetcher{
		Client: &http.Client{},
	}
}

// Fetch retrieves content from a URL via HTTP
func (hf *HTTPFetcher) Fetch(ctx context.Context, url string) ([]byte, error) {
	// Perform the request
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := hf.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("unexpected HTTP status: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// HTMLProcessor is a basic implementation of ContentProcessor for HTML content
type HTMLProcessor struct {
}

// Process extracts structured data from HTML content
func (hp *HTMLProcessor) Process(ctx context.Context, content []byte) (ProcessedData, error) {
	if len(content) == 0 {
		return ProcessedData{}, errors.New("empty content")
	}

	doc, err := html.Parse(bytes.NewReader(content))
	if err != nil {
		return ProcessedData{}, err
	}

	title := findValue(doc, "title")
	description := findValue(doc, "description")

	var keywords []string
	keywordsText := findValue(doc, "keywords")
	parts := strings.Split(keywordsText, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			keywords = append(keywords, part)
		}
	}

	if title == "" || description == "" || len(keywords) == 0 {
		return ProcessedData{}, errors.New("invalid HTML page")
	}

	return ProcessedData{
		Title:       title,
		Description: description,
		Keywords:    keywords,
		Timestamp:   time.Now(),
	}, nil
}

func findValue(n *html.Node, nodeName string) string {
	if n.Type == html.ElementNode && n.Data == nodeName {
		if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
			return n.FirstChild.Data
		}
	}
	if n.Type == html.ElementNode && n.Data == "meta" {
		var name, content string
		for _, a := range n.Attr {
			if a.Key == "name" {
				name = a.Val
			}
			if a.Key == "content" {
				content = a.Val
			}
		}
		if name == nodeName && content != "" {
			return content
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if val := findValue(c, nodeName); val != "" {
			return val
		}
	}
	return ""
}

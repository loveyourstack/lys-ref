package plosapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/loveyourstack/lys-ref/internal/stores/plos/plosdoc"
	"github.com/loveyourstack/lys/lystime"
)

// Documentation: https://api.plos.org/

const (
	baseUrl     string = "https://api.plos.org/search"
	timeoutSecs int    = 20
)

type Client struct {
	httpClient *http.Client
	logger     *slog.Logger
}

// NewClient creates a new Public Library of Science (PLOS) API client.
func NewClient(logger *slog.Logger) Client {

	return Client{
		httpClient: &http.Client{
			Timeout: time.Duration(timeoutSecs) * time.Second,
		},
		logger: logger.With("api", "plos"),
	}
}

func (c Client) doRequest(ctx context.Context, method, url string, body io.Reader) (respBody []byte, attempt, statusCode int, err error) {

	// start attempts loop
	maxAttempts := 3
	defaultBackoff := 5 * time.Second

	for {
		attempt++

		// check max attempts
		if attempt > maxAttempts {
			return nil, attempt, 0, fmt.Errorf("max attempts exceeded (%d)", maxAttempts)
		}

		// define request
		req, err := http.NewRequestWithContext(ctx, method, url, body)
		if err != nil {
			return nil, 0, 0, fmt.Errorf("http.NewRequestWithContext failed: %w", err)
		}

		// do request
		resp, err := c.httpClient.Do(req)
		if err != nil {

			// exit on context cancellation
			if errors.Is(err, context.Canceled) {
				return nil, attempt, 499, err // 499: Client closed request
			}

			// retry on context deadline exceeded
			if errors.Is(err, context.DeadlineExceeded) {
				c.logger.Info("context deadline exceeded, retrying", "attempt", attempt)
				_ = lystime.Sleep(ctx, defaultBackoff)
				continue
			}

			// retry on net timeout
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				c.logger.Info("request timed out, retrying", "attempt", attempt)
				_ = lystime.Sleep(ctx, defaultBackoff)
				continue
			}

			if resp != nil {
				statusCode = resp.StatusCode
			}
			return nil, attempt, statusCode, fmt.Errorf("c.httpClient.Do failed: %w", err)
		}

		// read body
		respBody, err = io.ReadAll(resp.Body)
		if err != nil {
			resp.Body.Close()
			return nil, attempt, resp.StatusCode, fmt.Errorf("io.ReadAll failed: %w", err)
		}

		// closing body immediately rather in defer due to this code being in a retry loop
		resp.Body.Close()

		// exit on success
		if resp.StatusCode == http.StatusOK {
			return respBody, attempt, resp.StatusCode, nil
		}

		// error: switch on status code
		switch resp.StatusCode {

		// retry on temporary server errors
		case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			c.logger.Info("temporary server error, retrying", "statusCode", resp.StatusCode, "attempt", attempt)
			_ = lystime.Sleep(ctx, defaultBackoff)
			continue

		// add handling for other codes as needed

		default:
			return nil, attempt, resp.StatusCode, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
		}

	} // next attempt
}

type Doc struct {
	Id       string   `json:"id"`
	Title    string   `json:"title"`
	Abstract []string `json:"abstract"`
	Subject  []string `json:"subject"`
	Body     string   `json:"body"`
}

type DocsResp struct {
	Response struct {
		NumFound int   `json:"numFound"`
		Start    int   `json:"start"`
		Docs     []Doc `json:"docs"`
	} `json:"response"`
}

// GetApiDocs returns the first <n> documents matching titleSearch.
func (c Client) GetApiDocs(ctx context.Context, titleSearch string, n int) (docs []Doc, err error) {

	params := url.Values{}
	params.Set("fl", "id,title,abstract,subject,body")
	params.Set("wt", "json")
	params.Set("q", "title:"+titleSearch)
	params.Set("rows", strconv.Itoa(n))
	docsUrl := baseUrl + "?" + params.Encode()

	respBody, _, _, err := c.doRequest(ctx, http.MethodGet, docsUrl, nil)
	if err != nil {
		return nil, fmt.Errorf("c.doRequest failed: %w", err)
	}

	// unmarshal body into struct
	respS := DocsResp{}
	err = json.Unmarshal(respBody, &respS)
	if err != nil {
		return nil, fmt.Errorf("json.Unmarshal failed: %w", err)
	}

	// extract docs
	for _, doc := range respS.Response.Docs {
		docs = append(docs, doc)
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("no documents found matching title search")
	}

	return docs, nil
}

func (c Client) GetDocuments(ctx context.Context, titleSearch string, n int) (items []plosdoc.Input, err error) {

	apiItems, err := c.GetApiDocs(ctx, titleSearch, n)
	if err != nil {
		return nil, fmt.Errorf("c.GetApiDocs failed: %w", err)
	}

	for _, apiItem := range apiItems {
		items = append(items, apiDocToItem(apiItem))
	}

	return items, nil
}

func apiDocToItem(apiItem Doc) (item plosdoc.Input) {

	item = plosdoc.Input{
		Abstract: strings.Join(apiItem.Abstract, "\n"),
		Body:     apiItem.Body,
		ExtId:    apiItem.Id,
		Subjects: apiItem.Subject,
		Title:    apiItem.Title,
	}

	return item
}

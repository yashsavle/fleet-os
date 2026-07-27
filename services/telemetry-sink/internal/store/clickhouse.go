package store

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClickHouse persists telemetry through ClickHouse's HTTP interface.
type ClickHouse struct {
	baseURL  string
	user     string
	password string
	database string
	table    string
	client   *http.Client
}

// NewClickHouse creates a bounded HTTP client for one target table.
func NewClickHouse(
	baseURL string,
	user string,
	password string,
	database string,
	table string,
	timeout time.Duration,
) *ClickHouse {
	return &ClickHouse{
		baseURL:  strings.TrimRight(baseURL, "/"),
		user:     user,
		password: password,
		database: database,
		table:    table,
		client:   &http.Client{Timeout: timeout},
	}
}

// Ping verifies that ClickHouse can execute a query.
func (c *ClickHouse) Ping(ctx context.Context) error {
	return c.execute(ctx, "SELECT 1", nil)
}

// Insert writes a batch atomically using JSONEachRow.
func (c *ClickHouse) Insert(ctx context.Context, rows []TelemetryRow) error {
	if len(rows) == 0 {
		return nil
	}
	var payload bytes.Buffer
	encoder := json.NewEncoder(&payload)
	for _, row := range rows {
		if err := encoder.Encode(row); err != nil {
			return fmt.Errorf("encode telemetry row: %w", err)
		}
	}
	query := fmt.Sprintf(
		"INSERT INTO %s.%s FORMAT JSONEachRow",
		quoteIdentifier(c.database),
		quoteIdentifier(c.table),
	)
	return c.execute(ctx, query, &payload)
}

func (c *ClickHouse) execute(ctx context.Context, query string, body io.Reader) error {
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return fmt.Errorf("parse ClickHouse URL: %w", err)
	}
	parameters := endpoint.Query()
	parameters.Set("query", query)
	endpoint.RawQuery = parameters.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), body)
	if err != nil {
		return fmt.Errorf("create ClickHouse request: %w", err)
	}
	request.SetBasicAuth(c.user, c.password)
	if body != nil {
		request.Header.Set("Content-Type", "application/x-ndjson")
	}
	response, err := c.client.Do(request)
	if err != nil {
		return fmt.Errorf("execute ClickHouse request: %w", err)
	}
	defer response.Body.Close()
	responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
	if readErr != nil {
		return fmt.Errorf("read ClickHouse response: %w", readErr)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf(
			"ClickHouse returned %s: %s",
			response.Status,
			strings.TrimSpace(string(responseBody)),
		)
	}
	return nil
}

func quoteIdentifier(value string) string {
	return "`" + strings.ReplaceAll(value, "`", "``") + "`"
}

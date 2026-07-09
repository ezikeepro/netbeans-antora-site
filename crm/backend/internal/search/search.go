// Package search integrates Elasticsearch for indexing shifts and token events,
// powering the analytical table's full-text and aggregation queries.
package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/elastic/go-elasticsearch/v8"
)

const ShiftIndex = "crm-shifts"

// Client wraps the Elasticsearch typed client. All methods degrade gracefully:
// indexing failures are logged but never block the primary Postgres write path.
type Client struct {
	es  *elasticsearch.Client
	log *slog.Logger
}

// Connect builds an Elasticsearch client. It does not fail if the cluster is
// briefly unavailable; callers should treat search as a best-effort subsystem.
func Connect(url string, log *slog.Logger) (*Client, error) {
	es, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{url}})
	if err != nil {
		return nil, err
	}
	return &Client{es: es, log: log}, nil
}

// EnsureIndices creates the shift index with an explicit mapping if missing.
func (c *Client) EnsureIndices(ctx context.Context) error {
	res, err := c.es.Indices.Exists([]string{ShiftIndex}, c.es.Indices.Exists.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	mapping := `{
	  "mappings": {
	    "properties": {
	      "shift_id":     {"type":"keyword"},
	      "producer_id":  {"type":"keyword"},
	      "operator_id":  {"type":"keyword"},
	      "operator_nickname": {"type":"text","fields":{"raw":{"type":"keyword"}}},
	      "platform":     {"type":"keyword"},
	      "status":       {"type":"keyword"},
	      "date":         {"type":"date","format":"yyyy-MM-dd"},
	      "tokens_total": {"type":"integer"},
	      "income_usd":   {"type":"double"}
	    }
	  }
	}`
	cr, err := c.es.Indices.Create(ShiftIndex,
		c.es.Indices.Create.WithBody(bytes.NewReader([]byte(mapping))),
		c.es.Indices.Create.WithContext(ctx))
	if err != nil {
		return err
	}
	defer cr.Body.Close()
	if cr.IsError() {
		b, _ := io.ReadAll(cr.Body)
		return fmt.Errorf("create index: %s", string(b))
	}
	return nil
}

// IndexShift upserts a shift document. Errors are logged, not returned, so the
// caller's transaction is never coupled to search availability.
func (c *Client) IndexShift(ctx context.Context, id string, doc any) {
	b, err := json.Marshal(doc)
	if err != nil {
		c.log.Warn("marshal shift doc", "err", err)
		return
	}
	res, err := c.es.Index(ShiftIndex, bytes.NewReader(b),
		c.es.Index.WithDocumentID(id),
		c.es.Index.WithContext(ctx))
	if err != nil {
		c.log.Warn("index shift", "err", err)
		return
	}
	defer res.Body.Close()
	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		c.log.Warn("index shift response", "status", res.Status(), "body", string(body))
	}
}

// Search runs a raw query body against the shift index and returns the decoded
// response.
func (c *Client) Search(ctx context.Context, query map[string]any) (map[string]any, error) {
	b, err := json.Marshal(query)
	if err != nil {
		return nil, err
	}
	res, err := c.es.Search(
		c.es.Search.WithContext(ctx),
		c.es.Search.WithIndex(ShiftIndex),
		c.es.Search.WithBody(bytes.NewReader(b)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, err
	}
	if res.IsError() {
		return nil, fmt.Errorf("search error: %v", out)
	}
	return out, nil
}

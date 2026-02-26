package es

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

const IndexName = "entity_index"

type Client struct {
	es *elasticsearch.Client
}

type EntityDoc struct {
	ID          string   `json:"id"`
	FQN         string   `json:"fqn"`
	EntityType  string   `json:"entity_type"`
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name,omitempty"`
	Description string   `json:"description,omitempty"`
	Owner       string   `json:"owner,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Columns     string   `json:"columns,omitempty"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
	Deleted     bool     `json:"deleted"`
}

type SearchResult struct {
	Total int64       `json:"total"`
	Hits  []EntityDoc `json:"hits"`
}

func NewClient(url string) (*Client, error) {
	cfg := elasticsearch.Config{
		Addresses: []string{url},
	}
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create ES client: %w", err)
	}

	// Test connection
	res, err := client.Info()
	if err != nil {
		log.Printf("WARNING: Elasticsearch not available at %s: %v", url, err)
		return &Client{es: client}, nil
	}
	defer res.Body.Close()
	log.Printf("Elasticsearch connected: %s", url)

	return &Client{es: client}, nil
}

func (c *Client) EnsureIndex(mappingJSON []byte) error {
	res, err := c.es.Indices.Exists([]string{IndexName})
	if err != nil {
		return fmt.Errorf("check index exists: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		return nil
	}

	res, err = c.es.Indices.Create(
		IndexName,
		c.es.Indices.Create.WithBody(bytes.NewReader(mappingJSON)),
	)
	if err != nil {
		return fmt.Errorf("create index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("create index error: %s", string(body))
	}

	log.Printf("ES index '%s' created", IndexName)
	return nil
}

func (c *Client) IndexDocument(doc EntityDoc) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	req := esapi.IndexRequest{
		Index:      IndexName,
		DocumentID: doc.ID,
		Body:       bytes.NewReader(data),
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), c.es)
	if err != nil {
		return fmt.Errorf("index document: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("index document error: %s", string(body))
	}
	return nil
}

func (c *Client) DeleteDocument(id string) error {
	req := esapi.DeleteRequest{
		Index:      IndexName,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(context.Background(), c.es)
	if err != nil {
		return fmt.Errorf("delete document: %w", err)
	}
	defer res.Body.Close()
	return nil
}

func (c *Client) Search(query string, entityType string, tags []string, page, size int) (*SearchResult, error) {
	must := []map[string]interface{}{}

	if query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"name^3", "display_name^2", "description", "fqn", "columns", "owner"},
				"type":   "best_fields",
			},
		})
	}

	if entityType != "" {
		must = append(must, map[string]interface{}{
			"term": map[string]interface{}{
				"entity_type": entityType,
			},
		})
	}

	if len(tags) > 0 {
		must = append(must, map[string]interface{}{
			"terms": map[string]interface{}{
				"tags": tags,
			},
		})
	}

	// Exclude deleted
	must = append(must, map[string]interface{}{
		"term": map[string]interface{}{
			"deleted": false,
		},
	})

	body := map[string]interface{}{
		"from": (page - 1) * size,
		"size": size,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
			},
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"name":        map[string]interface{}{},
				"description": map[string]interface{}{},
			},
		},
	}

	if query == "" {
		body["query"] = map[string]interface{}{
			"bool": map[string]interface{}{
				"must": must,
			},
		}
		body["sort"] = []map[string]interface{}{
			{"updated_at": map[string]interface{}{"order": "desc"}},
		}
	}

	data, _ := json.Marshal(body)
	res, err := c.es.Search(
		c.es.Search.WithIndex(IndexName),
		c.es.Search.WithBody(strings.NewReader(string(data))),
		c.es.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		bodyBytes, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("search error: %s", string(bodyBytes))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	hits := result["hits"].(map[string]interface{})
	total := int64(hits["total"].(map[string]interface{})["value"].(float64))
	hitList := hits["hits"].([]interface{})

	var docs []EntityDoc
	for _, h := range hitList {
		hit := h.(map[string]interface{})
		source := hit["_source"].(map[string]interface{})
		sourceJSON, _ := json.Marshal(source)
		var doc EntityDoc
		json.Unmarshal(sourceJSON, &doc)
		docs = append(docs, doc)
	}

	return &SearchResult{Total: total, Hits: docs}, nil
}

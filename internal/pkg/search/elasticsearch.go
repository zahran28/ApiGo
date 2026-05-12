package search

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"zaza/internal/config"
	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

type elasticsearchRepository struct {
	client *elasticsearch.Client
	index  string
}

// NewElasticsearchRepository creates a new instance of SearchRepository using Elasticsearch.
func NewElasticsearchRepository(cfg *config.Config) (repository.SearchRepository, error) {
	esCfg := elasticsearch.Config{
		Addresses: []string{cfg.ElasticsearchURL},
		Username:  cfg.ElasticsearchUser,
		Password:  cfg.ElasticsearchPassword,
	}

	client, err := elasticsearch.NewClient(esCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create elasticsearch client: %w", err)
	}

	// Verify connection
	_, err = client.Info()
	if err != nil {
		slog.Warn("Elasticsearch is not reachable at startup, indexing might fail", "url", cfg.ElasticsearchURL, "error", err)
	}

	return &elasticsearchRepository{
		client: client,
		index:  cfg.ElasticsearchIndex,
	}, nil
}

func (r *elasticsearchRepository) IndexProduct(ctx context.Context, p *entity.Product) error {
	// Prepare product data for indexing
	data := map[string]interface{}{
		"id":          p.ID.String(),
		"name":        p.Name,
		"description": p.Description,
		"sku":         p.SKU,
		"slug":        p.Slug,
		"price":       p.Price,
		"stock":       p.Stock,
		"is_active":   p.IsActive,
		"created_at":  p.CreatedAt,
		"updated_at":  p.UpdatedAt,
	}

	if p.CategoryID != nil {
		data["category_id"] = p.CategoryID.String()
	}

	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal product: %w", err)
	}

	req := esapi.IndexRequest{
		Index:      r.index,
		DocumentID: p.ID.String(),
		Body:       bytes.NewReader(body),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to index product in elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch index error: %s", res.Status())
	}

	return nil
}

func (r *elasticsearchRepository) DeleteProduct(ctx context.Context, id string) error {
	req := esapi.DeleteRequest{
		Index:      r.index,
		DocumentID: id,
		Refresh:    "true",
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete product from elasticsearch: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("elasticsearch delete error: %s", res.Status())
	}

	return nil
}

func (r *elasticsearchRepository) SearchProducts(ctx context.Context, query string, categoryID string, minPrice, maxPrice float64, limit, offset int) ([]string, int64, error) {
	// Build search query
	searchQuery := map[string]interface{}{
		"from": offset,
		"size": limit,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"is_active": true,
						},
					},
				},
			},
		},
	}

	boolQuery := searchQuery["query"].(map[string]interface{})["bool"].(map[string]interface{})

	if query != "" {
		boolQuery["must"] = append(boolQuery["must"].([]interface{}), map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"name^3", "description", "sku"},
				"fuzziness": "AUTO",
			},
		})
	}

	if categoryID != "" {
		boolQuery["must"] = append(boolQuery["must"].([]interface{}), map[string]interface{}{
			"term": map[string]interface{}{
				"category_id": categoryID,
			},
		})
	}

	if minPrice > 0 || maxPrice > 0 {
		rangeQuery := map[string]interface{}{
			"range": map[string]interface{}{
				"price": map[string]interface{}{},
			},
		}
		if minPrice > 0 {
			rangeQuery["range"].(map[string]interface{})["price"].(map[string]interface{})["gte"] = minPrice
		}
		if maxPrice > 0 {
			rangeQuery["range"].(map[string]interface{})["price"].(map[string]interface{})["lte"] = maxPrice
		}
		boolQuery["must"] = append(boolQuery["must"].([]interface{}), rangeQuery)
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, 0, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex(r.index),
		r.client.Search.WithBody(&buf),
		r.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, 0, err
	}
	defer res.Body.Close()

	if res.IsError() {
		var e map[string]interface{}
		if err := json.NewDecoder(res.Body).Decode(&e); err != nil {
			return nil, 0, fmt.Errorf("error parsing the response body: %s", err)
		}
		return nil, 0, fmt.Errorf("[%s] %s: %s", res.Status(), e["error"].(map[string]interface{})["type"], e["error"].(map[string]interface{})["reason"])
	}

	var rMap map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&rMap); err != nil {
		return nil, 0, err
	}

	hits := rMap["hits"].(map[string]interface{})
	total := int64(hits["total"].(map[string]interface{})["value"].(float64))
	
	var ids []string
	for _, hit := range hits["hits"].([]interface{}) {
		id := hit.(map[string]interface{})["_id"].(string)
		ids = append(ids, id)
	}

	return ids, total, nil
}

func (r *elasticsearchRepository) GetSuggestions(ctx context.Context, query string, limit int) ([]string, error) {
	if query == "" {
		return []string{}, nil
	}

	searchQuery := map[string]interface{}{
		"size": limit,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must": []interface{}{
					map[string]interface{}{
						"term": map[string]interface{}{
							"is_active": true,
						},
					},
					map[string]interface{}{
						"match_phrase_prefix": map[string]interface{}{
							"name": query,
						},
					},
				},
			},
		},
		"_source": []string{"name"},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, err
	}

	res, err := r.client.Search(
		r.client.Search.WithContext(ctx),
		r.client.Search.WithIndex(r.index),
		r.client.Search.WithBody(&buf),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("elasticsearch search error: %s", res.Status())
	}

	var rMap map[string]interface{}
	if err := json.NewDecoder(res.Body).Decode(&rMap); err != nil {
		return nil, err
	}

	hits := rMap["hits"].(map[string]interface{})["hits"].([]interface{})
	var suggestions []string
	seen := make(map[string]bool)

	for _, hit := range hits {
		source := hit.(map[string]interface{})["_source"].(map[string]interface{})
		name := source["name"].(string)
		if !seen[name] {
			suggestions = append(suggestions, name)
			seen[name] = true
		}
	}

	return suggestions, nil
}

func (r *elasticsearchRepository) DeleteIndex(ctx context.Context) error {
	req := esapi.IndicesDeleteRequest{
		Index: []string{r.index},
	}

	res, err := req.Do(ctx, r.client)
	if err != nil {
		return fmt.Errorf("failed to delete elasticsearch index: %w", err)
	}
	defer res.Body.Close()

	if res.IsError() && res.StatusCode != 404 {
		return fmt.Errorf("elasticsearch delete index error: %s", res.Status())
	}

	return nil
}

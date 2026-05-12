package worker

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"zaza/internal/domain/entity"
	"zaza/internal/domain/repository"

	"github.com/redis/go-redis/v9"
)

const (
	SearchQueueKey = "queue:search:sync"
)

type SearchTaskType string

const (
	TaskIndexProduct SearchTaskType = "IndexProduct"
	TaskDeleteProduct SearchTaskType = "DeleteProduct"
)

type SearchTask struct {
	Type      SearchTaskType  `json:"type"`
	ProductID string          `json:"product_id"`
	Product   *entity.Product `json:"product,omitempty"`
}

type SearchWorker struct {
	rdb        *redis.Client
	searchRepo repository.SearchRepository
}

func NewSearchWorker(rdb *redis.Client, searchRepo repository.SearchRepository) *SearchWorker {
	return &SearchWorker{
		rdb:        rdb,
		searchRepo: searchRepo,
	}
}

func (w *SearchWorker) Start(ctx context.Context) {
	slog.Info("SearchWorker started", "queue", SearchQueueKey)

	for {
		select {
		case <-ctx.Done():
			slog.Info("SearchWorker stopping...")
			return
		default:
			res, err := w.rdb.BLPop(ctx, 5*time.Second, SearchQueueKey).Result()
			if err != nil {
				if err != redis.Nil {
					slog.Debug("SearchWorker BLPop error", "error", err)
				}
				continue
			}

			if len(res) < 2 {
				continue
			}

			var task SearchTask
			if err := json.Unmarshal([]byte(res[1]), &task); err != nil {
				slog.Error("Failed to unmarshal search task", "error", err)
				continue
			}

			w.processTask(ctx, task)
		}
	}
}

func (w *SearchWorker) processTask(ctx context.Context, task SearchTask) {
	if w.searchRepo == nil {
		return
	}

	switch task.Type {
	case TaskIndexProduct:
		if task.Product != nil {
			if err := w.searchRepo.IndexProduct(ctx, task.Product); err != nil {
				slog.Error("SearchWorker: Failed to index product", "error", err, "id", task.Product.ID)
			} else {
				slog.Debug("SearchWorker: Product indexed", "id", task.Product.ID)
			}
		}
	case TaskDeleteProduct:
		// Not implemented in searchRepo yet, but placeholder
		slog.Warn("SearchWorker: DeleteProduct task received but not implemented", "id", task.ProductID)
	}
}

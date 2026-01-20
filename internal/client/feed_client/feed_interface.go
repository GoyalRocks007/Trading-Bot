package feedclient

import (
	"context"
	"net/http"
	"sync"
	"trading-bot/internal/models"
)

type IFeedClient interface {
	StartAuth(ctx context.Context) (string, error)
	HandleCallback(ctx context.Context, r *http.Request) error
	Start(wg *sync.WaitGroup, bus *models.Bus) error
	Stop() error
}

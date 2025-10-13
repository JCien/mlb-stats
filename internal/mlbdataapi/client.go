package mlbdataapi

import (
	"net/http"
	"time"

	"github.com/JCien/mlb-data/internal/mlbcache"
)

type Client struct {
	cache      mlbcache.Cache
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: mlbcache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}

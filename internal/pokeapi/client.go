package pokeapi

import (
	"github.com/JellyMarks/PokeDex/internal/pokecache"
	"time"
	"net/http"
)

type Client struct {
	cache *pokecache.Cache
	httpClient http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		cache: pokecache.NewCache(cacheInterval),
		httpClient: http.Client{
			Timeout: timeout,
		},
	}
}
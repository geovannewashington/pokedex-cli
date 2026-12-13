package api

import (
    "net/http"
    "time"

    "github.com/geovannewashington/pokedex-cli/internal/pokecache"
)

type Client struct {
    HTTP  *http.Client
    Cache pokecache.Cache
}

func NewClient() *Client {
    return &Client{
	HTTP:  &http.Client{Timeout: 10 * time.Minute},
	Cache: *pokecache.NewCache(5 * time.Minute),
    }
}

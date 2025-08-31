package proxy

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/AndreSuryana/caching-proxy/cache"
)

type ProxyHandler struct {
	Origin string
	Cache  *cache.Cache
	Client *http.Client
}

func NewProxyHandler(origin string, cache *cache.Cache) *ProxyHandler {
	return &ProxyHandler{
		Origin: origin,
		Cache:  cache,
		Client: http.DefaultClient,
	}
}

func (p *ProxyHandler) Handle(w http.ResponseWriter, r *http.Request) {
	// TODO: Use hashing to shorten and unified the length of cache key
	cacheKey := r.RequestURI

	cached, err := p.Cache.Get(cacheKey)
	if err == nil && len(cached) > 0 {
		w.Header().Add("X-Cache", "HIT")
		fmt.Fprint(w, cached)
		return
	}

	forward := p.Origin + r.RequestURI

	res, err := http.Get(forward)
	if err != nil {
		fmt.Fprintf(w, "forward error: %s", err)
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Fprintf(w, "error reading response: %s", err)
		return
	}

	w.Header().Add("X-Cache", "MISS")
	w.Write(body)

	err = p.Cache.Set(cacheKey, string(body), 15*time.Minute)
	if err != nil {
		fmt.Printf("Failed to cache the response for key '%s': %s\n", cacheKey, err)
	} else {
		fmt.Printf("Cached for key '%s'\n", cacheKey)
	}
}

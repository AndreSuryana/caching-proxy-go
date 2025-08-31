package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"

	"github.com/AndreSuryana/caching-proxy/args"
	"github.com/AndreSuryana/caching-proxy/cache"
	"github.com/AndreSuryana/caching-proxy/proxy"
)

func main() {
	// Arguments
	var (
		port   int
		origin string
	)

	flag.IntVar(&port, "port", 3000, "Port on which the caching proxy server will run.")
	flag.StringVar(&origin, "origin", "", "URL of the server to which the requests will be forwarded.")

	flag.Parse()

	if err := args.Validate(&port, &origin); err != nil {
		fmt.Fprintf(os.Stderr, "arguments error: %s\n\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Cache - Redis Client
	// TODO: Configure by ENV
	cache := cache.NewCache("localhost:6379")

	// HTTP Server
	ph := proxy.NewProxyHandler(origin, cache)
	http.HandleFunc("/", ph.Handle)

	fmt.Printf("Starting caching proxy on port %d with origin %s\n", port, origin)

	err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "HTTP server: %s\n\n", err)
		os.Exit(1)
	}
}

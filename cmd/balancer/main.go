package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/capybaracplusplus/go-load-balancer/internal/balancer"
	"github.com/capybaracplusplus/go-load-balancer/internal/config"
)

func main() {
	cfg, err := config.Load("config.json")
	if err != nil {
		log.Fatal(err)
	}

	addresses := cfg.Backends
	proxies := make([]*httputil.ReverseProxy, 0, len(addresses))

	for _, address := range addresses {
		target, err := url.Parse(address)
		if err != nil {
			log.Fatal(err)
		}

		proxy := httputil.NewSingleHostReverseProxy(target)
		proxies = append(proxies, proxy)
	}

	lb := balancer.New(proxies)
	addr := fmt.Sprintf(":%d", cfg.Port)
	log.Printf("Load balancer started on %s", addr)

	if err := http.ListenAndServe(addr, lb); err != nil {
		log.Fatal(err)
	}
}

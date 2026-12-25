package balancer

import (
	"net/http"
	"net/http/httputil"
	"sync/atomic"
)

type LoadBalancer struct {
	backends []*httputil.ReverseProxy
	current  atomic.Uint64
}

func New(backends []*httputil.ReverseProxy) *LoadBalancer {
	return &LoadBalancer{
		backends: backends,
	}
}

func (lb *LoadBalancer) nextBackend() *httputil.ReverseProxy {
	index := lb.current.Add(1) - 1
	return lb.backends[index%uint64(len(lb.backends))]
}

func (lb *LoadBalancer) ServeHTTP(
	w http.ResponseWriter,
	r *http.Request,
) {
	if len(lb.backends) == 0 {
		http.Error(w, "No available backends", http.StatusServiceUnavailable)
		return
	}

	backend := lb.nextBackend()
	backend.ServeHTTP(w, r)
}

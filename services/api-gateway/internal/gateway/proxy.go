package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// serviceProxy проксирует запросы в один upstream-микросервис.
type serviceProxy struct {
	target *url.URL
	proxy  *httputil.ReverseProxy
}

func newServiceProxy(rawURL string) (*serviceProxy, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	return &serviceProxy{target: u, proxy: httputil.NewSingleHostReverseProxy(u)}, nil
}

// Public проксирует без аутентификации. Любые клиентские X-User-ID и
// X-User-Role вырезаются, чтобы их нельзя было подделать вниз по стеку.
func (s *serviceProxy) Public() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Role")
		s.proxy.ServeHTTP(w, r)
	}
}

// Protected инжектит проверенные шлюзом X-User-ID и X-User-Role перед проксированием.
func (s *serviceProxy) Protected() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		r.Header.Del("X-User-Role")
		if uid := UserIDFromContext(r.Context()); uid != "" {
			r.Header.Set("X-User-ID", uid)
		}
		r.Header.Set("X-User-Role", RoleFromContext(r.Context()))
		s.proxy.ServeHTTP(w, r)
	}
}

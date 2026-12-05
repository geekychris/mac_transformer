package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// apiProxy serves the UI's same-origin "/api/*" calls by forwarding them to
// the local REST server with the per-install token attached. The token never
// reaches page JavaScript and the REST server needs no CORS.
func apiProxy(port int, token string, next http.Handler) http.Handler {
	target := &url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", port)}
	rp := &httputil.ReverseProxy{
		FlushInterval: -1, // stream SSE
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.URL.Path = strings.TrimPrefix(pr.In.URL.Path, "/api")
			pr.Out.URL.RawPath = ""
			pr.Out.Header.Set("Authorization", "Bearer "+token)
			pr.Out.Header.Del("Origin")
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			rp.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

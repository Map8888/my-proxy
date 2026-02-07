package main

import (
	"log"
	"net/http"
	"os"
	"github.com/elazarl/goproxy"
	"github.com/elazarl/goproxy/auth"
)

func main() {
	proxy := goproxy.NewProxyHttpServer()
	proxy.Verbose = false

	// تنظیم یوزرنیم و پسورد برای امنیت
	user := os.Getenv("PROXY_USER")
	pass := os.Getenv("PROXY_PASS")

	if user != "" && pass != "" {
		auth.ProxyBasic(proxy, "realm", func(u, p string) bool {
			return u == user && p == pass
		})
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Proxy started on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, proxy))
}

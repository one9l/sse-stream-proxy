package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("sseproxy", flag.ContinueOnError)
	listen := fs.String("listen", ":8080", "address to listen on")
	upstream := fs.String("upstream", "http://localhost:9000", "SSE upstream base URL")
	headerTimeout := fs.Duration("header-timeout", 10*time.Second, "upstream response header timeout")
	if err := fs.Parse(args); err != nil {
		return err
	}
	target, err := url.Parse(*upstream)
	if err != nil {
		return fmt.Errorf("parse upstream: %w", err)
	}
	if target.Scheme != "http" && target.Scheme != "https" {
		return fmt.Errorf("upstream scheme must be http or https")
	}
	if target.Host == "" {
		return fmt.Errorf("upstream host is required")
	}
	recorder := NewRecorder()
	proxy := NewProxy(target, recorder, *headerTimeout)
	mux := http.NewServeMux()
	mux.Handle("/stream", proxy)
	mux.Handle("/stats", recorder)
	server := &http.Server{Addr: *listen, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("sseproxy listening on %s upstream %s", *listen, target.Redacted())
	return server.ListenAndServe()
}

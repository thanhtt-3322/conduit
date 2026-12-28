package main

import (
	"log/slog"
	"net/http"
	"net/http/pprof"
	"time"
)

// startPprof mở /debug/pprof trên cổng RIÊNG, không chung với API: profile lộ
// cấu trúc chương trình và có thể bị lạm dụng để gây tải, nên chỉ bind
// localhost. Dùng mux riêng thay vì DefaultServeMux để không lỡ phơi ra thứ
// khác.
func startPprof(addr string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		slog.Info("pprof listening", "addr", addr)
		if err := server.ListenAndServe(); err != nil {
			slog.Error("pprof", "error", err)
		}
	}()
}

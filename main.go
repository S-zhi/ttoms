package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"btoms/auth"
	"btoms/engine"
	service "btoms/kitex_gen/ttoms/service/ttomsservice"

	kitexlog "github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
)

func main() {
	cfg, err := LoadConfig("config.json")
	if err != nil {
		log.Fatalf("load config failed: %v", err)
	}

	dbStore, err := engine.NewStore(cfg.MySQL.DSN)
	if err != nil {
		log.Fatalf("connect database failed: %v", err)
	}
	defer dbStore.Close()
	kitexlog.Info("MySQL connected")

	var model engine.ChatModel
	if cfg.DeepSeek.APIKey != "" && cfg.DeepSeek.APIKey != "sk-your-deepseek-api-key" {
		model = engine.NewDeepSeekChatModel(cfg.DeepSeek.APIKey, cfg.DeepSeek.BaseURL, cfg.DeepSeek.Model, nil)
		kitexlog.Info("Using DeepSeek model: " + cfg.DeepSeek.Model)
	} else {
		model = engine.NewMockChatModel(nil)
		kitexlog.Info("DeepSeek API key not configured, using MockChatModel")
	}

	mux := http.NewServeMux()

	userStore, err := auth.NewUserStore(cfg.MySQL.DSN)
	if err != nil {
		log.Fatalf("connect user db failed: %v", err)
	}
	if err := userStore.SeedDefault(); err != nil {
		log.Fatalf("seed default data failed: %v", err)
	}

	eng := engine.NewEngine(model, dbStore)
	handler := NewTtomsServiceImpl(eng, userStore)

	addr, err := net.ResolveTCPAddr("tcp", cfg.Server.KitexPort)
	if err != nil {
		log.Fatalf("resolve addr failed: %v", err)
	}

	svr := service.NewServer(
		handler,
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "TtomsService",
		}),
	)

	go func() {
		kitexlog.Infof("Btoms Kitex server starting on %s", cfg.Server.KitexPort)
		if err := svr.Run(); err != nil {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	authHandler := auth.NewHandler(userStore)
	authHandler.RegisterRoutes(mux)
	kitexlog.Info("Auth routes registered")

	handler.registerREST(mux)

	mux.HandleFunc("GET /api/project/{id}/stream", handler.handleSSE)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
			w.Write([]byte(indexHTML))
			return
		}
		http.NotFound(w, r)
	})

	httpSrv := &http.Server{
		Addr:    cfg.Server.HTTPPort,
		Handler: auth.Middleware(mux),
	}

	go func() {
		kitexlog.Infof("HTTP server starting on %s", cfg.Server.HTTPPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server stopped: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	kitexlog.Info("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(ctx); err != nil {
		kitexlog.Errorf("HTTP server shutdown error: %v", err)
	}
	if err := svr.Stop(); err != nil {
		kitexlog.Errorf("Kitex server shutdown error: %v", err)
	}

	kitexlog.Info("Servers stopped, exiting")
}

package main

import (
	"log"
	"net"
	"net/http"

	"btoms/engine"
	service "btoms/kitex_gen/ttoms/service/ttomsservice"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	kitexlog "github.com/cloudwego/kitex/pkg/klog"
)

func main() {
	model := engine.NewMockChatModel(nil)
	eng := engine.NewEngine(model)
	handler := NewTtomsServiceImpl(eng)

	addr, err := net.ResolveTCPAddr("tcp", ":8888")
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
		kitexlog.Info("Btoms Kitex server starting on :8888")
		if err := svr.Run(); err != nil {
			log.Fatalf("server stopped: %v", err)
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/project/", handler.handleSSE)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	kitexlog.Info("HTTP SSE server starting on :9090")
	if err := http.ListenAndServe(":9090", mux); err != nil {
		log.Fatalf("http server stopped: %v", err)
	}
}

package main

import (
	"log"
	"net"

	service "btoms/kitex_gen/ttoms/service/ttomsservice"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	kitexlog "github.com/cloudwego/kitex/pkg/klog"
)

func main() {
	addr, err := net.ResolveTCPAddr("tcp", ":8888")
	if err != nil {
		log.Fatalf("resolve addr failed: %v", err)
	}

	handler := new(TtomsServiceImpl)

	svr := service.NewServer(
		handler,
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{
			ServiceName: "TtomsService",
		}),
	)

	kitexlog.Info("Btoms server starting on :8888")

	if err := svr.Run(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

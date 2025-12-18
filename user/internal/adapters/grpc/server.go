package grpc

import (
	"fmt"
	"log"
	"net"

	"github.com/Vadim-Makhnev/microservices-go/config"
	"github.com/Vadim-Makhnev/microservices-go/internal/ports"
	userpb "github.com/Vadim-Makhnev/microservices-proto/golang/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Adapter struct {
	api    ports.APIPort
	config config.Config
	server *grpc.Server
	userpb.UnimplementedUserServiceServer
}

func NewAdapter(api ports.APIPort, cfg config.Config) *Adapter {
	return &Adapter{api: api, config: cfg}
}

func (a Adapter) Run() {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.config.Port))
	if err != nil {
		log.Fatalf("failed to listen on port: %d", a.config.Port)
	}

	grpcServer := grpc.NewServer()

	a.server = grpcServer
	userpb.RegisterUserServiceServer(grpcServer, &a)

	reflection.Register(grpcServer)

	if err := grpcServer.Serve(listen); err != nil {
		log.Fatalf("failed to serve grpc on port %d", a.config.Port)
	}
}

func (a Adapter) Stop() {
	a.server.Stop()
}

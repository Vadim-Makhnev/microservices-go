package grpc

import (
	"fmt"
	"log"
	"net"

	"github.com/Vadim-Makhnev/microservices-go/internal/ports"
	userpb "github.com/Vadim-Makhnev/microservices-proto/golang/user"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type Adapter struct {
	api    ports.APIPort
	port   int
	server *grpc.Server
	userpb.UnimplementedUserServiceServer
}

func NewAdapter(api ports.APIPort, port int) *Adapter {
	return &Adapter{api: api, port: port}
}

func (a Adapter) Run() {
	listen, err := net.Listen("tcp", fmt.Sprintf(":%d", a.port))
	if err != nil {
		log.Fatalf("failed to listen on port: %d", a.port)
	}

	grpcServer := grpc.NewServer()

	a.server = grpcServer
	userpb.RegisterUserServiceServer(grpcServer, &a)

	reflection.Register(grpcServer)

	if err := grpcServer.Serve(listen); err != nil {
		log.Fatalf("failed to serve grpc on port %d", a.port)
	}
}

func (a Adapter) Stop() {
	a.server.Stop()
}

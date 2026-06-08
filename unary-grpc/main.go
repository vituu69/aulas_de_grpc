package main

import (
	"github.com/vituu69/gRPC/unary-grpc/client"
	"github.com/vituu69/gRPC/unary-grpc/server"
)

func main() {
	go server.RunServer()
	client.RunClient()
}

package main

import (
	"github.com/vituu69/gRPC/serverside/client"
	"github.com/vituu69/gRPC/serverside/server"
)

func main() {

	go server.Run()
	client.Run()
}

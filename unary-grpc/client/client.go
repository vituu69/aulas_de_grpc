package client

import (
	"context"
	"fmt"

	"github.com/vituu69/gRPC/unary-grpc/pb"
	"google.golang.org/grpc"
)

func RunClient() {
	dial, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		panic(err) // nao quero tratar erro, meu foco e ir direto ao grpc
	}
	defer dial.Close()

	userClient := pb.NewUserClient(dial)

	user, err := userClient.AddUser(context.Background(), &pb.AddUserRequest{
		Id:   "1",
		Age:  40,
		Name: "test",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("primeiro usario criado %v\n", user)

	userClientGet, err := userClient.GetUser(context.Background(), &pb.GetUserRequest{
		Id: "1",
	})
	if err != nil {
		panic(err)
	}

	fmt.Printf("usuario %v\n", userClientGet)
}

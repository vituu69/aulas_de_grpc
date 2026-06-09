package client

import (
	"context"
	"fmt"
	"io"

	"github.com/vituu69/gRPC/serverside/pb"
	"google.golang.org/grpc"
)

func Run() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		panic(err)
	}

	defer conn.Close()

	client := pb.NewStatusServiceClient(conn)

	status, err := client.StreamStatus(context.Background(), &pb.StreamRequest{
		TraskId: "123",
	})

	if err != nil {
		panic(err)
	}

	for {
		res, err := status.Recv()
		if err != io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		fmt.Printf("status %s, progress: %d%% \n", res.GetMessage(), res.GetProgress())
	}
}

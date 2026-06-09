package server

import (
	"fmt"
	"net"
	"time"

	"github.com/vituu69/gRPC/serverside/pb"
	"google.golang.org/grpc"
)

type StatusServer struct {
	pb.UnimplementedStatusServiceServer
}

func (s *StatusServer) StreamStatus(req *pb.StreamRequest, stram grpc.ServerStreamingServer[pb.StreamResponse]) error {
	taskId := req.TraskId
	fmt.Printf("Streaming status for task id: %s", taskId)

	// status de 10% em 10% ate chrgar a 100
	for i := 0; i < 100; i += 10 {
		status := pb.StreamResponse{
			Message:  "progesso",
			Progress: int64(i),
		}

		err := stram.Send(&status)
		if err != nil {
			return err
		}

		time.Sleep(1 * time.Second)
	}

	return nil
}

func Run() {
	listen, err := net.Listen("tcp", ":50051")
	if err != nil {
		panic(err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterStatusServiceServer(grpcServer, &StatusServer{})
	if err := grpcServer.Serve(listen); err != nil {
		panic(err)
	}

}

package server

import (
	"context"
	"errors"
	"net"
	"sync"

	"github.com/vituu69/gRPC/unary-grpc/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type User struct {
	ID   string
	Name string
	age  int64
}

func RunServer() {
	listen, err := net.Listen("tcp", ":50051")

	if err != nil {
		panic(err)
	}

	s := grpc.NewServer()
	pb.RegisterUserServer(s, NewUserService())
	err = s.Serve(listen)
	reflection.Register(s)

	if err != nil {
		panic(err)
	}
}

type UserService struct {
	pb.UnimplementedUserServer

	users map[string]*User
	mu    sync.Mutex
}

func NewUserService() *UserService {
	return &UserService{
		users: make(map[string]*User),
	}
}

func (us *UserService) AddUser(ctx context.Context, req *pb.AddUserRequest) (*pb.AddUserResponse, error) {
	us.mu.Lock()
	defer us.mu.Unlock()

	user := &User{
		ID:   req.Id,
		Name: req.Name,
		age:  req.Age,
	}

	us.users[user.ID] = user

	return &pb.AddUserResponse{
		Id:   user.ID,
		Name: user.Name,
		Age:  user.age,
	}, nil
}

func (us *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	us.mu.Lock()
	defer us.mu.Unlock()

	user, ok := us.users[req.Id]
	if !ok {
		return nil, errors.New("user not found")
	}

	return &pb.GetUserResponse{
		Id:   user.ID,
		Name: user.Name,
		Age:  user.age,
	}, nil

}

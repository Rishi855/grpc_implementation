// Welcome to your channel go guruji

// Topic how to implement uniary operation in grpc

package main

import (
	"errors"
	"fmt"
	proto "grpc/server_send_stream_client_receive/protoc"
	// "io"
	"net"
	"strconv"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type server struct {
	proto.UnimplementedExampleServer
}

func main() {
	listener, tcpErr := net.Listen("tcp", ":9000")
	if tcpErr != nil {
		panic(tcpErr)
	}
	srv := grpc.NewServer() // engine
	proto.RegisterExampleServer(srv, &server{})
	reflection.Register(srv)

	if e := srv.Serve(listener); e != nil {
		panic(e)
	}
}


func (s *server) ServerReply(req *proto.HelloRequest, strem proto.Example_ServerReplyServer) error {
	fmt.Println("Got from client to start stream:", req.SomeString)
	for i := 0; i < 5; i++ {
		err := strem.Send(&proto.HelloResponse{Reply: "message " + strconv.Itoa(i) + " from server"})
		if err != nil {
			return errors.New("unable to send data from server")
		}
	}
	fmt.Print("All msg sent\n")
	return nil
}


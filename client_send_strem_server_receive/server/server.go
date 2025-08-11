// Welcome to your channel go guruji

// Topic how to implement uniary operation in grpc

package main

import (
	// "errors"
	"fmt"
	proto "grpc/client_send_strem_server_receive/protoc"
	"io"
	"net"
	// "strconv"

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

func (s *server) ServerReply(strem proto.Example_ServerReplyServer) error {
	for {
		req, err := strem.Recv()
		if err == io.EOF {
			break
		}
		fmt.Println(req.SomeString)
	}
	return strem.SendAndClose(&proto.HelloResponse{
		Reply: "Hello, all msg are received thanks!",
	})
}

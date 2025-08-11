package main

// Welcome to channel go guruji

// Topic grpc bi-directional streaming

import (
	"context"
	"fmt"
	proto "grpc/client_send_strem_server_receive/protoc"
	// "io"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var client proto.ExampleClient

func main() {
	// Connection to internal grpc server
	conn, err := grpc.Dial("localhost:9000", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		panic(err)
	}
	client = proto.NewExampleClient(conn)
	// implement rest api
	r := gin.Default()
	r.GET("/sent", clientConnectionServer)
	r.Run(":8000") // 8080

}

func clientConnectionServer(c *gin.Context) {
	stream, err := client.ServerReply(context.TODO())
	if err != nil {
		fmt.Println("Something error")
		return
	}
	send := 0
	for i := 0; i < 10; i++ {
		err := stream.Send(&proto.HelloRequest{SomeString: "message " + strconv.Itoa(i) + " from client"})
		if err != nil {
			fmt.Println("unable to send data")
			return
		}
		send++

	}
	resp, err := stream.CloseAndRecv()
	if err != nil {
		log.Println("Recv error:", err)
		return
	}


	fmt.Println("Server replied:", resp.Reply)
	c.JSON(http.StatusOK, gin.H{
		"msg_from_client_side": "Client sent all msg",
	})
}

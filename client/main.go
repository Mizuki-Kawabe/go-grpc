package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	pb "main/go_protocol_buffer"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// サーバーに接続
	conn, err := grpc.Dial("127.0.0.1:8000",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewOrderServiceClient(conn)

	// ---- コンソール入力 ----
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("注文数を入力してください: ")
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)

	quantity, err := strconv.Atoi(text)
	if err != nil {
		log.Fatalf("数字を入力してください: %v", err)
	}

	// ---- gRPC リクエスト ----
	req := &pb.OrderRequest{Quantity: int32(quantity)}

	res, err := client.GetTotal(context.Background(), req)
	if err != nil {
		log.Fatalf("Error calling GetTotal: %v", err)
	}

	fmt.Printf("合計金額: %d 円\n", res.TotalPrice)
}

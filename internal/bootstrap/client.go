package bootstrap

import (
	"log"
	"os"

	"github.com/xfhnbr/expenses/config"
	"github.com/xfhnbr/expenses/internal/client"
	"github.com/xfhnbr/expenses/internal/pb/core_api"
	"github.com/xfhnbr/expenses/internal/pb/parser_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func InitCoreClient(cfg *config.Config) *client.CoreClient {
	addr := os.Getenv("CORE_ADDR")
	if addr == "" {
		addr = "localhost:50051"
	}
	conn := connect(addr)
	coreAPI := core_api.NewCoreServiceClient(conn)
	return client.NewCoreClient(coreAPI)
}

func InitParserClient(cfg *config.Config) *client.ParserClient {
	addr := os.Getenv("PARSER_ADDR")
	if addr == "" {
		addr = "localhost:50052"
	}
	conn := connect(addr)
	parserAPI := parser_api.NewParserServiceClient(conn)
	return client.NewParserClient(parserAPI)
}

func connect(addr string) *grpc.ClientConn {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDisableServiceConfig(),
	)
	if err != nil {
		log.Panicf("ошибка подключения к gRPC-серверу %s: %v", addr, err)
	}
	return conn
}

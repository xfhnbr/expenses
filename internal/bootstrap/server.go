package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	httpSwagger "github.com/swaggo/http-swagger"
	bot_server "github.com/xfhnbr/expenses/internal/api/bot_service_api"
	core_server "github.com/xfhnbr/expenses/internal/api/core_service_api"
	parser_server "github.com/xfhnbr/expenses/internal/api/parser_service_api"
	spendingcreatedconsumer "github.com/xfhnbr/expenses/internal/consumer/spending_created_consumer"
	bot_api "github.com/xfhnbr/expenses/internal/pb/bot_api"
	core_api "github.com/xfhnbr/expenses/internal/pb/core_api"
	parser_api "github.com/xfhnbr/expenses/internal/pb/parser_api"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func AppRunCore(api core_server.CoreServiceAPI, spendingCreatedConsumer *spendingcreatedconsumer.SpendingCreatedConsumer) {
	go spendingCreatedConsumer.Consume(context.Background())

	if err := runGRPCServerCore(api); err != nil {
		panic(fmt.Errorf("failed to run gRPC server: %v", err))
	}
}

func runGRPCServerCore(api core_server.CoreServiceAPI) error {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	core_api.RegisterCoreServiceServer(s, &api)

	slog.Info("gRPC-server server listening on :50051")
	return s.Serve(lis)
}

func AppRunParser(api parser_server.ParserServiceAPI) {
	if err := runGRPCServerParser(api); err != nil {
		panic(fmt.Errorf("failed to run gRPC server: %v", err))
	}
}

func runGRPCServerParser(api parser_server.ParserServiceAPI) error {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	parser_api.RegisterParserServiceServer(s, &api)

	slog.Info("gRPC-server server listening on :50052")
	return s.Serve(lis)
}

func AppRunBot(api bot_server.BotServiceAPI) {
	go func() {
		if err := runGRPCServerBot(api); err != nil {
			panic(fmt.Errorf("failed to run gRPC server: %v", err))
		}
	}()

	if err := runGatewayServer(); err != nil {
		panic(fmt.Errorf("failed to run gateway server: %v", err))
	}
}

func runGRPCServerBot(api bot_server.BotServiceAPI) error {
	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		return err
	}

	s := grpc.NewServer()
	bot_api.RegisterBotServiceServer(s, &api)

	slog.Info("gRPC-server server listening on :50053")
	return s.Serve(lis)
}

func runGatewayServer() error {
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	swaggerPath := os.Getenv("swaggerPath")
	if _, err := os.Stat(swaggerPath); os.IsNotExist(err) {
		panic(fmt.Errorf("swagger file not found: %s", swaggerPath))
	}

	r := chi.NewRouter()
	r.Get("/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, swaggerPath)
	})
	r.Get("/docs/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger.json"),
	))

	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}

	err := bot_api.RegisterBotServiceHandlerFromEndpoint(ctx, mux, ":50053", opts)
	if err != nil {
		panic(err)
	}

	r.Mount("/", mux)

	slog.Info("gRPC-Gateway server listening on :8080")
	return http.ListenAndServe(":8080", r)
}

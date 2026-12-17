package bootstrap

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/student/go-task-tracker/task/internal/api"
	httpSwagger "github.com/swaggo/http-swagger"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

func NewHTTPServer(ctx context.Context, grpcAddr string,
	register func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error,
	spec []byte,
) (*http.Server, func(), error) {
	host, port, err := net.SplitHostPort(grpcAddr)
	if err != nil {
		return nil, nil, fmt.Errorf("gRPC listen address: %w", err)
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::":
		host = "::1"
	}
	connection, err := grpc.NewClient(net.JoinHostPort(host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDisableServiceConfig())
	if err != nil {
		return nil, nil, err
	}
	closeClient := func() { _ = connection.Close() }

	gateway := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
		}),
		runtime.WithForwardResponseOption(createdStatus),
	)
	if err := register(ctx, gateway, connection); err != nil {
		closeClient()
		return nil, nil, err
	}
	router := http.NewServeMux()
	router.Handle("/", gateway)
	router.Handle("GET /docs/", httpSwagger.Handler(httpSwagger.URL("/swagger.json")))
	router.HandleFunc("GET /swagger.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(spec)
	})

	return &http.Server{
		Handler:           http.MaxBytesHandler(router, 1<<20),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}, closeClient, nil
}

func createdStatus(ctx context.Context, writer http.ResponseWriter, _ proto.Message) error {
	metadata, ok := runtime.ServerMetadataFromContext(ctx)
	if ok && len(metadata.HeaderMD.Get(api.CreatedHeader)) > 0 {
		delete(metadata.HeaderMD, api.CreatedHeader)
		writer.Header().Del("Grpc-Metadata-X-Tracker-Created")
		writer.WriteHeader(http.StatusCreated)
	}
	return nil
}

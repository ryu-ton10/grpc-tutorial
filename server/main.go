package server

import (
	"net/http"

	"grpc-tutorial/client"
	"grpc-tutorial/pb"

	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"google.golang.org/grpc"
)

func main() {
	grpcServer := grpc.NewServer()
	pb.RegisterAuthenticationUserServiceServer(grpcServer, &client.YourServiceServerImpl{})
	wrappedServer := grpcweb.WrapServer(grpcServer, grpcweb.WithOriginFunc(func(origin string) bool {
		return origin == "http://localhost:3000"
	}))
	mux := http.NewServeMux()
	mux.Handle("/", http.HandleFunc(wrappedServer.ServeHTTP))
	hs := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	hs.ListenAndServe()
}

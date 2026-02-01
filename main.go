package main

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/hiderx/grpc_bookstore/proto"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func grpcHandlerFunc(gs http.Handler, hs http.Handler) http.Handler {
	return h2c.NewHandler(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ProtoMajor == 2 && strings.Contains(r.Header.Get("Content-Type"), "application/grpc") {
				gs.ServeHTTP(w, r)
			} else {
				hs.ServeHTTP(w, r)
			}
		}),
		&http2.Server{},
	)
}

func main() {
	db, err := NewDB("bookstore.db")
	if err != nil {
		panic(err)
	}
	server := &server{
		store: &BookStore{db: db},
	}

	grpcServer := grpc.NewServer(grpc.Creds(insecure.NewCredentials()))
	proto.RegisterBookStoreServer(grpcServer, server)

	gwmux := runtime.NewServeMux()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	proto.RegisterBookStoreHandlerFromEndpoint(ctx, gwmux, "localhost:50051", []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	})

	log.Fatal(http.ListenAndServe(":50051", grpcHandlerFunc(grpcServer, gwmux)))
}

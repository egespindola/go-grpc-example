package main

import (
	"database/sql"
	"log"
	"net"

	"github.com/egespindola/go-grpc-example/internal/database"
	"github.com/egespindola/go-grpc-example/internal/pb"
	"github.com/egespindola/go-grpc-example/internal/service"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	_ "modernc.org/sqlite"
)

const (
	APP_PORT = ":50051"
)

func main() {
	db, err := sql.Open("sqlite", "./db-sqlite.db?mode=memory")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	categoryDB := database.NewCategory(db)
	categoryService := service.NewCategoryService(categoryDB)

	grpcServer := grpc.NewServer()
	reflection.Register(grpcServer)

	pb.RegisterCategoryServiceServer(grpcServer, categoryService)

	listener, err := net.Listen("tcp", APP_PORT)
	if err != nil {
		// log.Fatalf("failed to listen: %v", err)
		panic(err)
	}
	defer listener.Close()

	log.Printf("Server is running on port %s", APP_PORT)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

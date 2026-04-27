hello: 
	echo "Hello World" 

protoc_gen_go:
	protoc --go_out=. --go-grpc_out=. proto/course_category.proto

protoc_gen_go_relative:
	protoc --go_out=internal/pb/. --go_opt=paths=source_relative \
	--go-grpc_out=internal/pb/. --go-grpc_opt=paths=source_relative \
	proto/course_category.proto

run_grpc_server:
	go run cmd/grpcServer/main.go

run_evans: 
	evans -r repl

build:
	go build -o cmd/grpcServer/grpcServer cmd/grpcServer/main.go

clean:
	rm -f internal/pb/*.pb.go 

.PHONY: protoc_gen_go protoc_gen_go_relative run_grpc_server run_evans build clean
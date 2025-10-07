PROTOC ?= protoc
PROTO_DIR := api
GO_OUT := .

PROTO_FILES := $(PROTO_DIR)/booking.proto

.PHONY: proto tidy

proto:
	$(PROTOC) \
		-I $(PROTO_DIR) \
		--go_out=$(GO_OUT) --go_opt=paths=source_relative \
		--go-grpc_out=$(GO_OUT) --go-grpc_opt=paths=source_relative \
		--grpc-gateway_out=$(GO_OUT) --grpc-gateway_opt=paths=source_relative \
		$(PROTO_FILES)

 tidy:
	go mod tidy

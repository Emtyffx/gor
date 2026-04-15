.PHONY: all run
all: build
run:
	go run ./cmd/gor

build:
	go build ./cmd/gor

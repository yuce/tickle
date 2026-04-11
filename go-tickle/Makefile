.PHONY: all generate clean test benchmark

all: generate

generate: y.go

y.go: parser.y
	goyacc -o y.go parser.y

clean:
	rm -f y.go y.output

test: generate
	go test -v ./...

benchmark:
		go test -bench=. -benchmem .

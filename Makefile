BINARY = flush_wal
LDFLAGS = -s -w

.PHONY: build clean build-linux

build:
	CGO_ENABLED=0 go build -ldflags="$(LDFLAGS)" -o $(BINARY) .

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $(BINARY).linux .

clean:
	rm -f $(BINARY)

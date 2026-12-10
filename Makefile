HOST	?= localhost
PORT	?= 4242
WORLD	?= yamls/world.yaml
LOCAL := $(HOME)/local


export CGO_CFLAGS := -O2 -g -I$(LOCAL)/usr/include
export CGO_LDFLAGS := -O2 -g -L$(LOCAL)/usr/lib64

all: build

install:
	go mod download

deps:
	mkdir -p $(LOCAL)/rpms
	cd $(LOCAL)/rpms && dnf download --arch=x86_64 libxkbcommon libxkbcommon-devel libXxf86vm libXxf86vm-devel
	cd $(LOCAL) && for f in rpms/*.rpm; do rpm2cpio "$$f" | cpio -idmu; done

build: build-server build-cli build-gui

build-server:
	go build -o server_bin ./server

build-cli:
	go build -o cli_bin ./cli_client

build-gui:
	go build -o gui ./gui_client

run-server: build-server
	./server_bin -port $(PORT) -world $(WORLD)

run-client: build-cli
	./cli_bin -host $(HOST) -port $(PORT)

run-client-gui: build-gui
	./gui -host $(HOST) -port $(PORT)


run-gui: build-gui
	./gui

fmt:
	gofmt -w server cli_client gui_client tools

lint:
	@files=$$(gofmt -l server cli_client gui_client tools); \
	if [ -n "$$files" ]; then echo "gofmt needed (run 'make fmt') on:"; echo "$$files"; exit 1; fi
	go vet ./...

clean:
	rm -f server_bin cli_bin gui

.PHONY: all install deps build build-server build-cli build-gui run-server run-client run-client-gui run-gui fmt lint clean
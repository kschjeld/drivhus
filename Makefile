all: generate build-rpi
generate:
	go generate ./...
build-rpi:
	GOOS=linux GOARCH=arm64 go build -o drivhus

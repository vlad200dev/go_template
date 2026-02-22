swagger:
	swag init -g cmd/myapp/main.go -o internal/docs

build: swagger
	go build ./...
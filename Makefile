all:
	go build -o ./vmdk ./bin

windows:
	GOOS=windows GOARCH=amd64 go build -o vmdk.exe ./bin/*.go

generate:
	cd parser/ && binparsegen conversion.spec.yaml | gofmt > vmdk_gen.go

test: FORCE
	go test -v ./...

FORCE:

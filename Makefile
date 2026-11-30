run:
	bootdev run
sub:
	yes | bootdev run -s
go:
	go run .
test:
	go test ./...
up:
	goose postgres 'postgres://olexandr:@localhost:5432/gator' up

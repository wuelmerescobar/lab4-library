run:
	go run ./cmd/api

build:
	go build -o server ./cmd/api

create-migration:
	migrate create -seq -ext=.sql -dir=./migrations $(name)

migrate-up:
	migrate -path ./migrations -database "$$LIBRARY_DB_DSN" up

migrate-down:
	migrate -path ./migrations -database "$$LIBRARY_DB_DSN" down 1

migrate-version:
	migrate -path ./migrations -database "$$LIBRARY_DB_DSN" version


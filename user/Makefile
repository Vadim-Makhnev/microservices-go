include .envrc

.PHONY: user/docker/up user/docker/run

user/docker/up:
	docker compose up --build -d

user/docker/down:
	docker compose down -v

user/local/up:
	go run ./cmd -db-dsn=${USER_DB_DSN} -jwt-secret=${JWT_SECRET} -jwt-expiry=${JWT_EXPIRY}
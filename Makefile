DB_URL=postgres://postgres:admin@localhost:5432/dispatcher?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

migrate-force:
	@read -p "Version: " version; \
	migrate -path migrations -database "$(DB_URL)" force $$version
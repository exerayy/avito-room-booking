.PHONY: up down seed test cover lint swag build clean

up:
	docker-compose up --build

down:
	docker-compose down

seed:
	@echo "Seeding database with test data..."
	@docker-compose exec -T postgres psql -U postgres -d bookings -c "\
		INSERT INTO users (id, email, password, role, created_at) \
		VALUES \
			('00000000-0000-0000-0000-000000000001', 'admin@example.com', '\$$2a\$$10\$$dummyhash', 'admin', NOW()), \
			('00000000-0000-0000-0000-000000000002', 'user@example.com', '\$$2a\$$10\$$dummyhash', 'user', NOW()) \
		ON CONFLICT (id) DO NOTHING;" || true
	@docker-compose exec -T postgres psql -U postgres -d bookings -c "\
		INSERT INTO rooms (id, name, description, capacity, created_at) \
		VALUES \
			('11111111-1111-1111-1111-111111111111', 'Acropolis', 'Large hall for board meetings and top-level talks', 18, NOW()), \
			('22222222-2222-2222-2222-222222222222', 'Focus', 'For quick meetings and task focus', 6, NOW()), \
			('33333333-3333-3333-3333-333333333333', 'Pivot', 'For key decisions and project presentations', 14, NOW()) \
		ON CONFLICT (id) DO NOTHING;" || true
	@docker-compose exec -T postgres psql -U postgres -d bookings -c "\
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time) \
		VALUES \
			('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa', '11111111-1111-1111-1111-111111111111', '{1,2,3,4,5}', '09:00', '18:00'), \
			('bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb', '22222222-2222-2222-2222-222222222222', '{1,2,3,4,5}', '08:00', '20:00'), \
			('cccccccc-cccc-cccc-cccc-cccccccccccc', '33333333-3333-3333-3333-333333333333', '{1,2,3,4,5,6,7}', '10:00', '16:00') \
		ON CONFLICT (room_id) DO NOTHING;" || true
	@echo "✓ Database seeded successfully"

test:
	go test ./internal/... -v

cover:
	go test ./internal/... -coverprofile=coverage.out
	go tool cover -func=/tmp/cover.out | grep total
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

lint:
	golangci-lint run

swag:
	swag init -g ./cmd/server/main.go -o ./docs

build:
	go build -o bin/server ./cmd/server

clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	docker-compose down -v

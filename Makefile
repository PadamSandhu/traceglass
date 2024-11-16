.PHONY: build run test test-go test-web dev-web seed clean

build:
	cd web && npm install --no-package-lock && npm run build
	mkdir -p bin
	go build -o bin/traceglass ./cmd/traceglass

run: build
	./bin/traceglass -addr :4318 -wal traceglass.wal -static-dir web/dist

test: test-go test-web

test-go:
	go test -race ./...

test-web:
	cd web && npm test && npx tsc --noEmit

dev-web:
	cd web && npm run dev

seed:
	bash scripts/seed-traces.sh

clean:
	rm -rf bin web/dist traceglass.wal

# Run `make help` for the list.
.PHONY: help test embedded-up embedded-demo embedded-down separate-up separate-demo separate-down

help:
	@echo "make test           vet and test the three Go modules (no Docker needed)"
	@echo "make embedded-up    start the embedded example in Docker  (http://localhost:8081)"
	@echo "make embedded-demo  run the guided tour against it"
	@echo "make embedded-down  stop it and delete its data"
	@echo "make separate-up    start the kernel project, then the features project (http://localhost:8082)"
	@echo "make separate-demo  run the guided tour against it"
	@echo "make separate-down  stop both projects and delete the data"

test:
	cd shop && go vet ./... && go test -race -count=1 ./...
	cd embedded && go vet ./... && go test -race -count=1 ./...
	cd separate/app && go vet ./...

embedded-up:
	cd embedded && docker compose up -d --build --wait

embedded-demo:
	BASE=http://localhost:8081 scripts/demo.sh

embedded-down:
	cd embedded && docker compose down -v

# The kernel project first: it waits for the features project to join it.
separate-up:
	cd separate/kernel && docker compose up -d --build
	cd separate/app && docker compose up -d --build

separate-demo:
	BASE=http://localhost:8082 scripts/demo.sh

separate-down:
	cd separate/app && docker compose down
	cd separate/kernel && docker compose down -v

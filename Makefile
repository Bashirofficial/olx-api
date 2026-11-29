
.PHONY: build run

# PHONY declares targets that are not actual files.
# This ensures Make always executes these targets.

# Without PHONY, Make checks whether a file with the
# same name as the target exists. If it does, Make
# might consider the target already up to date.

# @ suppresses the command from being displayed in the terminal.

build:
	@go build -o bin/api ./cmd/api

run: build
	@./bin/api

.PHONY: types dist
.DEFAULT_GOAL := dist

dist:
	@rm -rf dist
	@mkdir dist
	@if ! command -v tygo > /dev/null 2>&1; then \
		go install github.com/mateothegreat/tygo@latest; \
	fi
	@tygo generate
	@echo "types generated"
	@ls -la dist

proto/setup:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

release:
	b && release
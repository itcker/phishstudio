APP      := gophish
VERSION  := $(shell cat VERSION)
GO       ?= go
NPM      ?= npm
GOFLAGS  := -mod=vendor
BIN_DIR  := build
LDFLAGS  := -s -w

.PHONY: all assets build test vet fmt fmt-check clean release help

all: vet test build

help:
	@echo "make assets     构建前端资源（gulp），go build 前必须先跑"
	@echo "make build      编译当前平台二进制到 $(BIN_DIR)/$(APP)"
	@echo "make test       运行全部单元测试"
	@echo "make vet        静态检查"
	@echo "make fmt        格式化全部 Go 代码（不含 vendor）"
	@echo "make fmt-check  检查格式（不改文件，未格式化则失败）"
	@echo "make release    交叉编译 linux/amd64 发布二进制"
	@echo "make clean      删除 $(BIN_DIR)"

# 前端资源:embed.go 用 //go:embed static 把整个 static/ 打进二进制。
# 而 static/js/dist 与 static/css/dist 是 gulp 构建产物、被 .gitignore 排除,
# 不先构建就会产出"没有样式和脚本"的残缺二进制（页面空白/错乱）。
assets:
	@echo ">> 构建前端资源"
	@test -d node_modules || $(NPM) ci --no-audit --no-fund
	@$(NPM) run build
	@test -f static/js/dist/vendor.min.js || { echo "!! 前端构建失败: 缺少 static/js/dist/vendor.min.js"; exit 1; }
	@test -f static/css/dist/gophish.css || { echo "!! 前端构建失败: 缺少 static/css/dist/gophish.css"; exit 1; }
	@echo ">> 前端就绪: $$(find static/js/dist -name '*.js' | wc -l) 个 JS / $$(find static/css/dist -name '*.css' | wc -l) 个 CSS"

build: assets
	$(GO) build $(GOFLAGS) -o $(BIN_DIR)/$(APP) .
	@echo ">> 产物: $(BIN_DIR)/$(APP) ($$(stat -c%s $(BIN_DIR)/$(APP)) 字节)"

test:
	$(GO) test $(GOFLAGS) -count=1 ./...

vet:
	$(GO) vet $(GOFLAGS) ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

fmt-check:
	@out=$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*')); \
	if [ -n "$$out" ]; then \
		echo "以下文件需要 gofmt（运行 make fmt）:"; echo "$$out" | head -20; \
		echo "共 $$(echo "$$out" | wc -l) 个文件"; exit 1; \
	fi

release: assets
	@mkdir -p $(BIN_DIR)
	GOOS=linux GOARCH=amd64 CGO_ENABLED=1 $(GO) build $(GOFLAGS) -trimpath \
		-ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$(APP)-linux-amd64 .
	@echo "release: $(BIN_DIR)/$(APP)-linux-amd64 (v$(VERSION), $$(stat -c%s $(BIN_DIR)/$(APP)-linux-amd64) 字节)"

clean:
	rm -rf $(BIN_DIR)

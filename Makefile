SHELL := /bin/bash
.DEFAULT_GOAL := help

GO ?= go
PNPM ?= pnpm
BACKEND_PORT ?= 8080
FRONTEND_PORT ?= 5173
HEALTH_PATH ?= /healthz
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
BIN := bin/open-pxe
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.date=$(BUILD_DATE)

.PHONY: help install dev build build-web build-server build-arm64 test lint check clean

help: ## 显示可用命令
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

install: ## 安装前后端依赖（幂等）
	$(GO) mod download
	cd web && $(PNPM) install --frozen-lockfile

dev: ## 一条命令启动前后端，Ctrl-C 一起退出
	BACKEND_PORT=$(BACKEND_PORT) FRONTEND_PORT=$(FRONTEND_PORT) HEALTH_PATH=$(HEALTH_PATH) bash scripts/dev.sh

build: build-web build-server ## 构建内嵌前端的单二进制

build-web: ## 构建 Vue 前端并嵌入后端目录
	cd web && $(PNPM) build
	mkdir -p internal/webui/dist
	cp -R web/dist/. internal/webui/dist/

build-server: ## 构建当前平台后端二进制
	mkdir -p bin
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/open-pxe

build-arm64: ## 交叉编译 Linux ARM64 二进制
	mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o bin/open-pxe-arm64 ./cmd/open-pxe

test: ## 运行后端测试
	$(GO) test ./... -count=1

lint: ## 后端 gofmt/vet + 前端类型检查
	@out="$$(gofmt -l cmd internal)"; if [ -n "$$out" ]; then echo "以下文件未格式化："; echo "$$out"; exit 1; fi
	$(GO) vet ./...
	cd web && $(PNPM) typecheck

check: lint test build ## CI 与提交前的统一入口

clean: ## 清理构建产物与临时文件
	rm -rf bin .dev web/dist
	find internal/webui/dist -mindepth 1 ! -name .gitkeep -delete

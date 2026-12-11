# TrendDash 常用命令。作者：ixxxxoooo
.PHONY: help test vet fmt build build-universal run demo shots selftest clean

help: ## 显示帮助
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-18s %s\n", $$1, $$2}'

test: ## 运行全部测试（含竞态检测）
	go test -race -count=1 ./...

vet: ## go vet + mygo vet
	go vet ./...
	go tool mygo vet

fmt: ## 检查格式（有未格式化文件时失败）
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "请先运行 gofmt -w ." && exit 1)

build: ## 构建当前架构的 .app 与 .dmg（输出到 build/）
	go tool mygo build

build-universal: ## 构建 Intel + Apple 芯片通用的 .app 与 .dmg
	go tool mygo build -platform darwin/universal

run: ## 开发模式运行（热重载，真实行情）
	go tool mygo dev

demo: ## 开发模式运行，使用内置演示行情（不访问网络）
	TRENDDASH_DEMO=1 go tool mygo dev

shots: ## 无头渲染各界面截图到 /tmp/shots
	TRENDDASH_SHOT_DIR=/tmp/shots go test -count=1 ./internal/gui

selftest: ## 构建后在真实窗口环境里跑冒烟自检
	go tool mygo build
	TRENDDASH_DEMO=1 TRENDDASH_DATA_DIR=$$(mktemp -d) build/darwin-arm64/TrendDash.app/Contents/MacOS/TrendDash --selftest=smoke --selftest-out=/tmp/trenddash-selftest.json; cat /tmp/trenddash-selftest.json

clean: ## 清理构建产物
	rm -rf build

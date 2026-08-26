基于 Go 实现的砖隧道窑调度 Web 项目，一款后端服务，处理窑车温区推送、出站指令与烧成批次落库。

# BrickKiln Tunnel

砖隧道窑 / 窑车温区推送指令调度

Read `PROJECT.md` for the product scope, who uses it, and what the records mean. This is not a generic CMS.

## Run

```bash
set GOTOOLCHAIN=local
set CGO_ENABLED=0
go test ./... -count=1
go run ./cmd/server -addr 127.0.0.1:8080 -db ./data.sqlite
go run ./cmd/seed -db ./data.sqlite
```

Open http://127.0.0.1:8080/ for the console.

# Elevator 电梯物联网维保平台

小区与写字楼的电梯接入物联网：轿厢网关按次上报乘梯与故障事件，平台维护每台
电梯的运行状态，按周期生成维保报告；部件按使用记录累计寿命，困人事件触发
救援通知并确认，年检窗口到期前聚合提醒，告警量受配额约束，全链路事件留审计。

## 构建与运行

```bash
go build -mod=vendor ./...
go test -mod=vendor -count=1 ./...
go vet -mod=vendor ./...
```

启动服务：

```bash
go run ./cmd/server -addr :8099 -data ./data
```

控制台页面：/elevators、/rides、/rescue、/audit

## Docker

```bash
bash build_benzhi_docker.sh elevator linux/amd64
docker run --rm -p 8099:8099 elevator bash -c 'go run ./cmd/server -addr :8099 -data /tmp/data'
```

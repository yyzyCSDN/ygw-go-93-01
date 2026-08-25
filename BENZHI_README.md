基于 Go 实现的高楼二次供水加压泵组控制系统项目，一款楼宇供水控制服务，完成分区加压泵组控制、恒压供水、水箱液位与水泵轮换管理。

# WaterBoosterControl

WaterBoosterControl 是高层建筑二次供水的加压泵组控制服务。系统按分区维持恒压供水，泵组变频调速稳压，水箱液位低时自动补水，泵组按运行时长轮换均衡磨损，市政停水或设备故障时告警并保护设备，运行过程逐条写入运行记录。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/waterbooster -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开控制台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/v1/status` 查询泵组、分区、水箱、轮换与运行记录概况
- `GET /api/v1/pumps` 查询泵组列表
- `POST /api/v1/pumps/start` 启动水泵
- `POST /api/v1/pumps/stop` 停止水泵
- `POST /api/v1/pumps/manual` 设置水泵手动/自动
- `POST /api/v1/zones/pressure` 上报分区压力
- `POST /api/v1/tank/fill` 触发水箱补水
- `POST /api/v1/rotate` 泵组轮换
- `POST /api/v1/recover` 控制服务恢复
- `GET /api/v1/alarms` 查询告警
- `GET /api/v1/events` 查询运行事件
- `GET /api/v1/report` 查询运行报告

## 状态机

- 供水：idle -> pressurizing -> constant -> stopping -> idle
- 水箱：low -> filling -> high -> idle
- 轮换：idle -> swapping -> settled

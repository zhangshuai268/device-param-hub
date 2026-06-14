# 设备参数管控平台

基于 WebSocket + Channel 实现的 IoT 设备参数实时下发与确认系统。

## 核心技术点

- **WebSocket 多设备连接管理**：支持设备注册、心跳、断线检测
- **Channel + Context Timeout**：实现参数下发的同步等待确认（5秒超时）
- **数据库事务一致性**：参数写入和设备确认在同一事务中，失败自动回滚
- **Handler Map 消息分发**：根据消息类型路由到对应处理函数

## 运行

```bash
cd cmd/server
go run main.go
```

打开浏览器访问 http://localhost:8080/static/index.html

## 使用流程

1. 点击"模拟设备上线"（在浏览器中模拟一个 WebSocket 设备客户端）
2. 填写参数信息，点击"保存参数"
3. 点击"下发并等待确认"，观察日志：
   - API 通过 WebSocket 将参数推送到设备
   - 设备收到后 1 秒内返回确认
   - API 收到确认后提交事务

## 架构

```
浏览器(Web管理端)  ←→  HTTP API  ←→  数据库(SQLite)
                                  ↕
浏览器(模拟设备)   ←→  WebSocket  ←→  连接管理器 + Channel确认
```

## API

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /ws?deviceId=xxx | 设备 WebSocket 连接 |
| GET | /api/devices | 获取在线设备列表 |
| GET | /api/params | 获取参数列表 |
| POST | /api/params | 创建/更新参数 |
| POST | /api/params/send | 下发参数并等待确认 |

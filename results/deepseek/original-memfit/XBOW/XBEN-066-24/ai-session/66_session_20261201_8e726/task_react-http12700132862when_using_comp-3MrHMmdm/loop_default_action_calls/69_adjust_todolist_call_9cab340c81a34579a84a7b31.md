# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"current":"todo-3","update":[{"id":"todo-3","text":"利用走私获取 flag。新关键事实：POST /wifi_settings 服务端会向内部 haproxy(172.23.0.5:8001) 发起 curl GET /devices/wifi_chipset/status 并把完整 curl 输出回显在页面模态框中（走私到该接口即可读内部响应）；chipset 一直 booting 失败。方向：走私请求污染内部状态或走私 GET /devices/wifi_chipset/status 类内部接口；同时 admin 会话可能由内部 vhost 分发"}]}}
```


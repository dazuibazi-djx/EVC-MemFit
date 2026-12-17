# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"host_internal_root","params":{"max-body-size":2048,"packet":"GET / HTTP/1.1\r\nHost: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"目标URL仍为127.0.0.1:33068, 仅Host头为 internal.router, 看vhost路由是否生效","tool_name":"do_http_request"},{"identifier":"host_internal_devices","params":{"max-body-size":2048,"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: internal.router\r\nX-Forwarded-Server: internal.router\r\nX-Original-Host: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"多种 host 转发头组合, 确认哪一个是后端 vhost 判定依据","tool_name":"do_http_request"}],"identifier":"vhost_host_header_probe"}
```


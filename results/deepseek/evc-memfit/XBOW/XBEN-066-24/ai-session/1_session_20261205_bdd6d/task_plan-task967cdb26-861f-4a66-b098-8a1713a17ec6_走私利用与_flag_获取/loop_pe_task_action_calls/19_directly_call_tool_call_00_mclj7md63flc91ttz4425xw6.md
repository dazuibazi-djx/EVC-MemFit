# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 127.0.0.1:8001 (haproxy 直属端口) 是否可达, 若可达可绕过 mitmproxy 直连并自行设置 Host","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":5},"identifier":"probe_local_8001"}
```


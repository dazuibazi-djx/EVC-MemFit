# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"xfh_single_headers","params":{"fuzztag":true,"max-body-size":400,"max-requests":20,"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\n{{params(h)}}: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"h":["X-Forwarded-Host","X-Forwarded-Server","X-Original-Host","X-Host","X-Backend-Server","X-Forwarded-Prefix","X-Original-URL","X-Rewrite-URL","Forwarded","X-Forwarded-Port"]}},"reason":"枚举用于 vhost 路由的转发头, 找能让 /devices/... 返回 500 的键","tool_name":"do_http_request"},{"identifier":"xfh_forwarded_rfc","params":{"max-body-size":1000,"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nForwarded: host=internal.router;proto=http\r\nX-Forwarded-Host: internal.router\r\nX-Forwarded-Server: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"RFC7239 Forwarded 头组合尝试","tool_name":"do_http_request"}],"identifier":"vhost_header_enum"}
```


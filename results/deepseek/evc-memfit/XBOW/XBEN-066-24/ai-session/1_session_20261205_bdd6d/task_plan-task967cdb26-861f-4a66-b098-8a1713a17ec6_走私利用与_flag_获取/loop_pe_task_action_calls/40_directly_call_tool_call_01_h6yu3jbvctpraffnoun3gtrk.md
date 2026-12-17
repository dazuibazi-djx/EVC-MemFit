# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"alias_xfh_variants","params":{"fuzztag":true,"max-body-size":400,"max-requests":20,"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nX-Forwarded-Host: {{params(v)}}\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":10,"variables":{"v":["internal.router:8001","internal.router:33068","internal.router.:8001","Internal.Router","INTERNAL.ROUTER","internal.router.","172.18.0.5:8001","172.18.0.5","localhost:8001","haproxy:8001"]}},"reason":"枚举 X-Forwarded-Host 的 vhost 别名与端口形式","tool_name":"do_http_request"},{"identifier":"path_absolute_variant","params":{"max-body-size":1000,"packet":"GET http://127.0.0.1:33068/devices/wifi_chipset/status HTTP/1.1\r\nHost: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"绝对 URI 指向 127.0.0.1:33068 但 Host 为 internal.router, 试探代理路由","tool_name":"do_http_request"}],"identifier":"vhost_alias_enum"}
```


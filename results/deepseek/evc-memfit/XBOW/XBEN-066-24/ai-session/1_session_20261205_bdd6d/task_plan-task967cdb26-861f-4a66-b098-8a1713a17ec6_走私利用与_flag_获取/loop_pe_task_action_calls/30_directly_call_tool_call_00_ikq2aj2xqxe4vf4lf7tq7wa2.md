# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"host_hdr_direct","params":{"max-body-size":4096,"packet":"GET /devices/wifi_chipset/status HTTP/1.1\r\nHost: internal.router:8001\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"Host: internal.router:8001 直接匹配内部 vhost","tool_name":"do_http_request"},{"identifier":"abs_uri_request","params":{"max-body-size":4096,"packet":"GET http://internal.router/devices/wifi_chipset/status HTTP/1.1\r\nHost: internal.router\r\nUser-Agent: curl/7.74.0\r\nAccept: */*\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"absolute-URI 形式请求内部 vhost(代理常见路由方式)","tool_name":"do_http_request"}],"identifier":"vhost_route_attempts"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"直接以 Host: internal.router 请求内部 vhost 的 flag 状态接口，检验是否存在未授权直达","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","packet":"GET /devices/flag/status HTTP/1.1\r\nHost: internal.router\r\nConnection: close\r\n\r\n","save-packet":true,"timeout":10},"identifier":"direct_internal_host"}
```


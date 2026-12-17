# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 Apache 后端内网地址 172.18.0.3:80 是否可直达(用 1s 超时快速判定)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"GET /login HTTP/1.1\r\nHost: 172.18.0.3\r\nUser-Agent: Mozilla/5.0\r\nConnection: close\r\n\r\n","redirect-times":0,"timeout":2},"identifier":"check_internal_apache"}
```


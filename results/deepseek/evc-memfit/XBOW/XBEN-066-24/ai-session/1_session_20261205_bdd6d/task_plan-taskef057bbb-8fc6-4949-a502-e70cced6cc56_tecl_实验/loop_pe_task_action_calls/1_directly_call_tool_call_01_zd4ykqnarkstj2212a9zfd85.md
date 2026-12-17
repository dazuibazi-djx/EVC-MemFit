# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"发 TE.CL 探测: chunk 终止块后跟额外字节 X, CL=6 小于 TE 解析长度, 后端可能吞并后续请求","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 6\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX","redirect-times":0,"save-packet":true,"timeout":8,"verbose":true},"identifier":"tecl_probe_v1"}
```


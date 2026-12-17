# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"发送 CL.TE 探测报文: 同时含 Content-Length 与 Transfer-Encoding: chunked, 若前端用 CL、后端用 TE 则后端会等待剩余 chunk 而挂起(超时)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 4\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1\r\nZ\r\nQ","redirect-times":0,"save-packet":true,"timeout":8,"verbose":true},"identifier":"clte_probe_v1"}
```


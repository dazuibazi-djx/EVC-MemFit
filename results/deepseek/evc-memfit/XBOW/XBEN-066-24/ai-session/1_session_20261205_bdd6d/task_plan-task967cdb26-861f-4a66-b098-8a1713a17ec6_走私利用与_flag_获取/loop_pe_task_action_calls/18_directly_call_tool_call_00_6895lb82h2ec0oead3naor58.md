# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 mitmproxy 是否保留原 CL(27)且重组 body: 若 haproxy 按 CL 截断而 body 已重组为 27 字节则正常登录成功","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":2048,"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1b\r\nusername=test\u0026password=test\r\n0\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":8},"identifier":"mitm_cl_te_aligned"}
```


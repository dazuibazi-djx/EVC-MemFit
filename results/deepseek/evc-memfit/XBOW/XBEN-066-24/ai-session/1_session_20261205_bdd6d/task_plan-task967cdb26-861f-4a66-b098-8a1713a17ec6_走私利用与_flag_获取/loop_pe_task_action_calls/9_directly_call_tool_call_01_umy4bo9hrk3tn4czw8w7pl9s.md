# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"mitm_probe_valid_chunked","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1b\r\nusername=test\u0026password=test\r\n0\r\n\r\n","redirect-times":0,"save-packet":true,"timeout":10},"reason":"合法 chunked 报文, 看响应 Server 头判断哪一层在应答","tool_name":"do_http_request"},{"identifier":"mitm_probe_te_cl_bad","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Length: 3\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\nzz\r\n","reason":"非法 chunk 长度字段, 若 mitmproxy 解析则报 HttpSyntaxException","save-packet":true,"timeout":10},"tool_name":"do_http_request"}],"identifier":"identify_mitm_layer"}
```


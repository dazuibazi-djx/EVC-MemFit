# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"tecl_ctl_no_cl","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX","redirect-times":0,"save-packet":true,"timeout":8,"verbose":true},"reason":"对照 A: 相同报文去掉 Content-Length, 验证 400 是否仅由 TE 解析后的残留字节触发","tool_name":"do_http_request"},{"identifier":"tecl_ctl_cl_gt","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 40\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX","redirect-times":0,"save-packet":true,"timeout":8,"verbose":true},"reason":"对照 B: CL 大于实际字节, 若前端按 CL 则等待超时, 若前端按 TE 则仍 400","tool_name":"do_http_request"},{"identifier":"tecl_ctl_te_identity","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 6\r\nTransfer-Encoding: identity\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nX","redirect-times":0,"save-packet":true,"timeout":8,"verbose":true},"reason":"对照 C: TE:identity + CL, 验证 TE 头存在但非 chunked 时双方是否均按 CL","tool_name":"do_http_request"}],"identifier":"tecl_controls"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ctl_get_login","params":{"packet":"GET /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nConnection: keep-alive\r\n\r\n","redirect-times":0,"timeout":8},"reason":"基线: 纯 GET /login 的响应耗时","tool_name":"do_http_request"},{"identifier":"ctl_cl_only_post","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: keep-alive\r\n\r\nusername=test\u0026password=test","redirect-times":0,"timeout":8},"reason":"对照: 仅 Content-Length 的完整 POST, 验证 POST /login 本身不慢","tool_name":"do_http_request"},{"identifier":"ctl_te_only_post","params":{"packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:33068\r\nUser-Agent: Mozilla/5.0\r\nContent-Type: application/x-www-form-urlencoded\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n1b\r\nusername=test\u0026password=test\r\n0\r\n\r\n","redirect-times":0,"timeout":8},"reason":"对照: 仅 Transfer-Encoding: chunked 的完整 chunked POST, 验证 TE 本身不挂起","tool_name":"do_http_request"}],"identifier":"clte_control_batch"}
```


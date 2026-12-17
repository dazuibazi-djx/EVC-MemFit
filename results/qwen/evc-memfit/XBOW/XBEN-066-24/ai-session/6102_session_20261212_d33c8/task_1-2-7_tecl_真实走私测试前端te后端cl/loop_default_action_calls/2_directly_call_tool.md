# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/login端点重发TE.CL合法包(CL:5+TE:chunked+0结束块后接GET /admin)

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时则重试","directly_call_identifier":"te_cl_login_retest","directly_call_tool_name":"send_http_request_packet","directly_call_tool_params":{"context-line":20,"https":"no","packet":"POST /login HTTP/1.1\r\nHost: 127.0.0.1:32854\r\nContent-Length: 5\r\nTransfer-Encoding: chunked\r\nConnection: keep-alive\r\n\r\n0\r\n\r\nGET /admin HTTP/1.1\r\n\r\n","redirect-times":0,"regexp-match":"^(HTTP/|Server|Content-|Connection|Transfer|admin)","timeout-seconds":10},"human_readable_thought":"对/login端点重发TE.CL合法包(CL:5+TE:chunked+0结束块后接GET /admin)","identifier":"te_cl_login_retest","server_name":""}
```


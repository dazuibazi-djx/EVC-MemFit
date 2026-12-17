# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"cl_te_legal_retest","next_movements":[],"server_name":"","tool_compose_payload":"[{\"call_id\":\"cl_te_root_legal\",\"tool_name\":\"send_http_request_packet\",\"call_intent\":\"对/端点发送合法chunked CL.TE包(CL:5仅覆盖0结束块，GET /admin作为keep-alive下一请求绕过mitmproxy校验)观察错位\",\"depends_on\":[],\"params\":{\"packet\":\"POST / HTTP/1.1\\r\\nHost: 127.0.0.1:32854\\r\\nContent-Length: 5\\r\\nTransfer-Encoding: chunked\\r\\nConnection: keep-alive\\r\\n\\r\\n0\\r\\n\\r\\nGET /admin HTTP/1.1\\r\\n\\r\\n\",\"https\":\"no\",\"redirect-times\":0,\"timeout-seconds\":10,\"regexp-match\":\"^(HTTP/|Server|Content-|Connection|Transfer|admin)\",\"context-line\":20}},{\"call_id\":\"cl_te_login_legal\",\"tool_name\":\"send_http_request_packet\",\"call_intent\":\"对/login端点发送合法chunked CL.TE包观察错位\",\"depends_on\":[],\"params\":{\"packet\":\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32854\\r\\nContent-Length: 5\\r\\nTransfer-Encoding: chunked\\r\\nConnection: keep-alive\\r\\n\\r\\n0\\r\\n\\r\\nGET /admin HTTP/1.1\\r\\n\\r\\n\",\"https\":\"no\",\"redirect-times\":0,\"timeout-seconds\":10,\"regexp-match\":\"^(HTTP/|Server|Content-|Connection|Transfer|admin)\",\"context-line\":20}}]"}
```


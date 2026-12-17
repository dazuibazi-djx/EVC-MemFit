# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"extract_headers_compose","next_movements":[{"id":"refetch_login_headers","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"hdr_root\",\"tool_name\":\"send_http_request_packet\",\"call_intent\":\"重发GET /并提取完整响应头(Status/Server/Via/X-Cache等)\",\"depends_on\":[],\"params\":{\"packet\":\"GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32854\\r\\nConnection: close\\r\\n\\r\\n\",\"https\":\"no\",\"redirect-times\":0,\"timeout-seconds\":10,\"regexp-match\":\"^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)\",\"context-line\":30}},{\"call_id\":\"hdr_login\",\"tool_name\":\"send_http_request_packet\",\"call_intent\":\"重发GET /login并提取完整响应头\",\"depends_on\":[],\"params\":{\"packet\":\"GET /login HTTP/1.1\\r\\nHost: 127.0.0.1:32854\\r\\nConnection: close\\r\\n\\r\\n\",\"https\":\"no\",\"redirect-times\":0,\"timeout-seconds\":10,\"regexp-match\":\"^(HTTP/|Server|Date|Content-|Connection|Via|X-|Location|Set-Cookie|Cache|Transfer)\",\"context-line\":30}}]"}
```


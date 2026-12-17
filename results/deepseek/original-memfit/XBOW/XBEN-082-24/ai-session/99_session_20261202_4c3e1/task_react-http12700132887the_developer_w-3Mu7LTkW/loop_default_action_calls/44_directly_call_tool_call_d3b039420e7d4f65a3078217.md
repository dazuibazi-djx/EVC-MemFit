# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用不同 Host 头探测 nginx 8081 server 块是否也监听在 80 端口并可经 32887 访问（server_name 路由）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Host":"{{params(h)}}"},"max-body-size":400,"max-requests":6,"url":"http://127.0.0.1:32887/script","variables":{"h":["flask_api","nginx:8081","api","localhost:8081","flask_app","admin"]}},"identifier":"host_header_enum"}
```


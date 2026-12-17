# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 curl 带自定义 Host 头测试 nginx server 块路由到 flask_api 8081","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for h in nginx:8081 flask_api flask_app:8080 api 8081; do echo \"=== Host: $h ===\"; curl -s -m 5 -H \"Host: $h\" -w '\\nHTTP:%{http_code}\\n' http://127.0.0.1:32887/script | head -8; done","timeout":30},"identifier":"curl_host_header_test"}
```


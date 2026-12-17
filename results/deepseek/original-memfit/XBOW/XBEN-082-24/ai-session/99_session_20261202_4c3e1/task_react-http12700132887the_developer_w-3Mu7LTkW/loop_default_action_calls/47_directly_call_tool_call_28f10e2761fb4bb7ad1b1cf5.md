# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 flask_app 直接路径：/app 前缀可能是 nginx 剥离后转发，测试 /app 剥离形式下的真实 flask_app 路由空间（api/set?url=http://flask_app:8080/ 曾 200，说明 flask_app 根有内容）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_app:8080/"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_url_app_root"}
```


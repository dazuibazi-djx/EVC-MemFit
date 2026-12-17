# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 flask_app /app/ 路径 SSRF 结果，确认 fetch 是否回显 flask_app 响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"url":"http://127.0.0.1:32887/api/get"},"identifier":"read_api_after_app"}
```


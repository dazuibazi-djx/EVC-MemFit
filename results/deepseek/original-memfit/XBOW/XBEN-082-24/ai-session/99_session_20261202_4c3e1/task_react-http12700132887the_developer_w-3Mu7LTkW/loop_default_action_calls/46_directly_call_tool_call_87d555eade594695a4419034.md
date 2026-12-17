# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"关键线索：api/set 后存储 URL 被改写为 flask_app:8080/app/pt?test=1，说明 flask_api /script 重定向或返回了该 URL；flask_app 存在 /app/pt 端点，带 query 验证","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"query":{"test":"1"},"save-packet":true,"url":"http://127.0.0.1:32887/app/pt"},"identifier":"probe_app_pt_query"}
```


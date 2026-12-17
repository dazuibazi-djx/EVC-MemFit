# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"关键实验：把 name 设为恶意模板 payload，再把 API URL 设回 flask_api:8081/script 触发 flask_api 拉取脚本（脚本可能读取 name 并在 flask_app 渲染/eval），先恢复 name 为可注入载体","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"{{7*7}}"},"url":"http://127.0.0.1:32887/name/set"},"identifier":"set_name_payload"}
```


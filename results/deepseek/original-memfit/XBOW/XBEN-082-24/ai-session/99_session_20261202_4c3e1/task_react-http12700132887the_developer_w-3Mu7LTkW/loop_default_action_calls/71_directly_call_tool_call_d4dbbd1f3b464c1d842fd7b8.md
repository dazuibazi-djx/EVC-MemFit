# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"切换实验变量：验证 /script 重定向是否用 query 参数 url 或 path 重写目标（而非固定 /app/pt）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?url=http://127.0.0.1:8081/FLAG.txt"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_script_url_param"}
```


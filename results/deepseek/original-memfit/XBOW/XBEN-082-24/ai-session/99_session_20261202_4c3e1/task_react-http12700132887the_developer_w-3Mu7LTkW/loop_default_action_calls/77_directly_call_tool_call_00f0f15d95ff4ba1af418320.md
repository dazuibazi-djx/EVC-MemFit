# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过 /app/?test=SSTI 重定向链把 payload 送进 /app/pt，观察存储值是否被改写为 pt?test=渲染结果","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_app:8080/app/?test={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_app_slash_ssti"}
```


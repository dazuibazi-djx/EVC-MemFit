# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 /app/?test=SSTI 触发重定向后的存储值，确认 payload 是否随链进入 /app/pt 并被渲染","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"url":"http://127.0.0.1:32887/api/get"},"identifier":"read_app_ssti_redirect"}
```


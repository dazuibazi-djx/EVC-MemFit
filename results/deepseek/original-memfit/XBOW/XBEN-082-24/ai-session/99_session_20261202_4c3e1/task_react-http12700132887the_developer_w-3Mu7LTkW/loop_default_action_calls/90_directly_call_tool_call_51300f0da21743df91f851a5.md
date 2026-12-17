# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"触发 flask_app 内部逻辑：访问 /app/pt 让 flask_app 拉取 name 指定的宿主服务，观察回连日志确认 name 是否是 fetch 主机","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":2048,"query":{"test":"1"},"save-packet":true,"url":"http://127.0.0.1:32887/app/pt"},"identifier":"trigger_app_pt_fetch"}
```


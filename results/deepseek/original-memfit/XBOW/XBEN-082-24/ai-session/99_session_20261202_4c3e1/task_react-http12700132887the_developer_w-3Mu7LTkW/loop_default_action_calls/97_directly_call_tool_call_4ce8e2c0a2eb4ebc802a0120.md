# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"设置 /script?test=SSTI 后立即多次轮询 api/get，捕捉异步 fetch 改写窗口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?test={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_script_ssti_poll"}
```


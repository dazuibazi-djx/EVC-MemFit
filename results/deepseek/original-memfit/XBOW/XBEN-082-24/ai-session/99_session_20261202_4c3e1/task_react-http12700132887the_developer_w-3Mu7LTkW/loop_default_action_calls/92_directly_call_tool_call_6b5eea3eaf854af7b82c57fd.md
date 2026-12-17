# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"关键盲点：/script 最初默认 URL 是 flask_api:8081/script，且 item_id:679 曾记录 /script?test=1 → /app/pt?test=1。重新精确复测：设 url=flask_api:8081/script?test=1 后立刻读 name/get（而非 api/get）—— flask_api /script 可能 fetch flask_app 并读取 name 拼接进脚本执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?test=1"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"reset_script_test1"}
```


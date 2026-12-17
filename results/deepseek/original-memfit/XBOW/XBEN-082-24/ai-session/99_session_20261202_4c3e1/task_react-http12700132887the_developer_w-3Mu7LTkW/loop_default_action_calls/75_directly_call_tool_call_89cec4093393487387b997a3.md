# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"利用 /app/ → /app/pt?test=1 重定向链，把 SSTI payload 通过 /script?test= 传入 /app/pt，若 pt 渲染模板，最终存储 URL 或响应将出现 49","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?test={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_script_test_ssti_chain"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"改换参数变量：flask_app 内部端点 /app/pt 用 name 参数测试 SSTI 渲染（此前 test 参数无渲染迹象）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_app:8080/app/pt?name={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_pt_name_ssti"}
```


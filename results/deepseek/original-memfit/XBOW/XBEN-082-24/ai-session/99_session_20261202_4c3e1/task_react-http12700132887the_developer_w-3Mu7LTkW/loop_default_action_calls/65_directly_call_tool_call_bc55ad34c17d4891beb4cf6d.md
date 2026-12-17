# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"决定性实验：向 flask_app 内部端点 /app/pt 传入 SSTI payload（test 参数曾触发成功链路），观察回显是否被模板渲染","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_app:8080/app/pt?test={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_url_pt_ssti"}
```


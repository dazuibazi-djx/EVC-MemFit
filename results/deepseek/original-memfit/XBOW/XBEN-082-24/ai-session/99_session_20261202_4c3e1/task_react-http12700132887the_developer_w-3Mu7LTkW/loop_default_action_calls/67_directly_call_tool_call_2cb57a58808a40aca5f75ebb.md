# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"决定性复测：flask_api /script 带 query 时确实发生 URL 改写（item_id:679），现在带 SSTI payload 进 query，看 flask_api 是否把 query 内容插入重定向 URL 之外还执行了什么","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_api:8081/script?test={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_script_ssti_query"}
```


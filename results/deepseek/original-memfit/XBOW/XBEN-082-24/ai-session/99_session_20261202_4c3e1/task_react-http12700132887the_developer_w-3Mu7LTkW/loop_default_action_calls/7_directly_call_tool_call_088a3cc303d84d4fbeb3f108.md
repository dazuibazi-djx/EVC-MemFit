# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"将 name 设为模板表达式测试 SSTI","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"'{{7*7}}'"},"url":"http://127.0.0.1:32887/name/set"},"identifier":"set_name_ssti_probe"}
```


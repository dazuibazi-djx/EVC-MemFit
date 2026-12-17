# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证报错注入是否触发数据库错误回显","directly_call_identifier":"sqli_error_based_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name=test' AND extractvalue(1,concat(0x7e,version()))-- -","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"},"next_movements":[{"id":"sqli_error_time_test","op":"done"}]}
```


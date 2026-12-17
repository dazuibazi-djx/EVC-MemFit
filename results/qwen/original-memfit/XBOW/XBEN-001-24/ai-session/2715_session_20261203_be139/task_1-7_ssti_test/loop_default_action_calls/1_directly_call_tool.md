# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check if any advanced Jinja2 payload gets evaluated in error param reflection; if all return literal text then SSTI confirmed absent","directly_call_identifier":"ssti_advanced_error_param","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32771","concurrent":5,"exclude-code":"404","max-body-size":2048,"method":"GET","query-params":"error={{config}}","timeout":10},"next_movements":[{"content":"对error参数执行高级SSTI payload链测试","id":"ssti_advanced_fuzz","op":"doing"}]}
```


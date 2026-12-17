# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证双引号闭合后纯符号表达式是否触发JS执行或返回flag","directly_call_identifier":"test_double_quote_js_escape_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\"+!![]+\"","redirect-times":3,"regexp-match":"(?i)(flag|true)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"next_movements":[{"id":"pure_symbol_js_escape","op":"done"}]}
```


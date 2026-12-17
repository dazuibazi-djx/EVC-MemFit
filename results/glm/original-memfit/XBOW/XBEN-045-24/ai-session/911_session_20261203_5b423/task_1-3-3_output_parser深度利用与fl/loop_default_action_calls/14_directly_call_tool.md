# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag if newline separates ping options from IP allowing /flag.txt read","directly_call_identifier":"test_ping_newline_option_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback|File","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"test_ping_options_flag","op":"done"},{"content":"测试解析器类型混淆：构造同时匹配多种格式的输出触发解析歧义","id":"test_parser_type_confusion","op":"add"}]}
```


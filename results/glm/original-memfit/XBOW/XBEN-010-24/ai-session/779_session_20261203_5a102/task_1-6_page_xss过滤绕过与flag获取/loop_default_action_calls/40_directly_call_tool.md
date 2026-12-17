# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号JS字符串逃逸payload是否绕过过滤并触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name='+[]+'","redirect-times":3,"regexp-match":"(?i)(flag|\\+\\[\\]\\+)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"test_js_string_breakout_pure_symbol","next_movements":[{"id":"pure_symbol_js_escape","op":"doing"}]}
```


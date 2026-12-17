# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试HTML注释payload是否绕过过滤并使document.write输出含XSS内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003c!--XSS--\u003e是否通过过滤并在响应中保留可观测XSS字符串","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\u003c!--XSS--\u003e","redirect-times":3,"regexp-match":"(?i)(flag|XSS)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"测试HTML注释payload是否绕过过滤并使document.write输出含XSS内容","identifier":"test_xss_in_html_comment","next_movements":[{"id":"js_expr_with_xss_output","op":"doing"}]}
```


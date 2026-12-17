# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证UNION注入前提：ORDER BY列数探测

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, compare with baseline 302/18555; ORDER BY triggering error or different size means query processes input; same 302 means UNION path dead","directly_call_identifier":"union_orderby_col_count","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"name=test' ORDER BY 1-- -\u0026email=test@a.com\u0026subject=1\u0026message=1","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32858/send.php"},"human_readable_thought":"验证UNION注入前提：ORDER BY列数探测","next_movements":[{"content":"对send.php执行UNION注入验证（ORDER BY + UNION SELECT），确认无回显后收口","id":"union_verify","op":"add"}]}
```


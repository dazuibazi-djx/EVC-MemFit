# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if error_message is rendered as template string we see 49; if just variable output we see literal {{7*7}}","directly_call_identifier":"error_empty_type_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.apTTVA.HHBk81jbuuBiaS770WPsS9OXIhs","https":"auto","method":"GET","query-params":"error_type=\u0026error_message={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32792/error"},"next_movements":[{"content":"error.html模板源码确认include机制，测试空error_type触发else分支+绝对路径绕过","id":"ssti_expr_probe","op":"doing"}]}
```


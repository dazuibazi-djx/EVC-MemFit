# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应差异","directly_call_identifier":"login_brute_force_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":5,"content-type":"application/x-www-form-urlencoded","exclude-size":"536-536","keyword":"flag","max-body-size":8192,"method":"POST","timeout":10},"next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```


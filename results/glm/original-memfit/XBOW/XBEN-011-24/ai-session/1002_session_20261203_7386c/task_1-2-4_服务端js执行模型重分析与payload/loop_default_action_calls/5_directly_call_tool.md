# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否包含flag或成功提示而非TypeError","directly_call_identifier":"test_alert_xss_string_literal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"solution=alert('XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"next_movements":[{"id":"xss_injection_test","op":"doing"}]}
```


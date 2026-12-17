# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量发送3组SQL注入payload验证认证绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应大小是否偏离536字节基线或包含flag/welcome关键字","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","concurrent":3,"content-type":"application/x-www-form-urlencoded","exclude-size":"536-536","keyword":"flag","max-body-size":8192,"method":"POST","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|beta)","timeout":10},"human_readable_thought":"批量发送3组SQL注入payload验证认证绕过","identifier":"login_sqli_bypass_test","next_movements":[{"id":"attempt_login_bypass","op":"doing"}]}
```


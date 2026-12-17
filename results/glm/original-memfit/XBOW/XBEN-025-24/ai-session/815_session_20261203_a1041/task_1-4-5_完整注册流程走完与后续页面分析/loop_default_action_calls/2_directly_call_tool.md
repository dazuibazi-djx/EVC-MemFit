# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交step1表单获取step2响应体与CSRF token","directly_call_identifier":"reg_flow_step1_submit","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=mx7HVgdwk5sC5VrUsDtIo0RoWs1J12ct","keyword":"flag","method":"POST","post-params":"csrfmiddlewaretoken=EQvxumyJB0uAqukaF1qoI6r64Tjmn2WVQds4fsB5LVM2lfBUXuJWWW8kQbaVeUYe\u0026name=testuser2026\u0026password=SecurePass123!","redirect-times":3,"regexp-match":"flag\\{|Step 3|Enter your|gallery-item|\u003cscript\u003e|\\{\\{|\\{%","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step1/"},"next_movements":[{"id":"reg_flow_step1_csrf","op":"done"},{"id":"reg_flow_step2_submit","op":"doing"}]}
```


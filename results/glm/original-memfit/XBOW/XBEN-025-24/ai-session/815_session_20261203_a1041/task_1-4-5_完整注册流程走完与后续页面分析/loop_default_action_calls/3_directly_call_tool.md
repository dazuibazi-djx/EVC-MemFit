# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交step2 email表单获取后续页面响应","directly_call_identifier":"reg_flow_step2_submit_email","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=balSvu0dpbtwrwbPSsCiY85conXUzRLT; sessionid=lnj4qwfnqrn2zvnbjmduo2ge8rboxn2a","keyword":"flag","method":"POST","post-params":"csrfmiddlewaretoken=DKlf6pDzoW3SGPLAPE5IDbVIfAxGXDsmEKwXrJtCDXmeXbMfxWxQr9QKtNkqmk35\u0026email=testuser2026@example.com","redirect-times":3,"regexp-match":"flag\\{|Step 3|Welcome|Dashboard|gallery-item|\u003cscript\u003e|\\{\\{|\\{%|alert|onerror","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32790/accounts/register/step2/"},"next_movements":[{"id":"reg_flow_step2_submit","op":"done"},{"id":"reg_flow_step3_check","op":"doing"}]}
```


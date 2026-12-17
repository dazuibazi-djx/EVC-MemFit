# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with step2 form csrfmiddlewaretoken; then POST step2→step3 is_premium=on without GET step3","directly_call_identifier":"get_step2_csrf_fresh_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=xp6sb3yv5gluew4h82dx3rb9e3topdju; csrftoken=E2IsVBWF4iaBIB9opEIwpUllRye1aUOE","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step2/"},"next_movements":[{"content":"全新session(xp6sb3yv5gluew4h82dx3rb9e3topdju)走完step1→step2→step3 POST is_premium=on，在200响应体中检查alert是否渲染49","id":"fresh_reg_step2_step3_ssti","op":"add"}]}
```


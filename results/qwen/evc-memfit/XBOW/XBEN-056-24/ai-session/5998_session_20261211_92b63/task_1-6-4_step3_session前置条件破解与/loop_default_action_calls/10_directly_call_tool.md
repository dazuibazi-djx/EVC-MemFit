# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with step2 form and CSRF token for new session","directly_call_identifier":"get_step2_fresh_csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz","https":"auto","keyword":"csrfmiddlewaretoken","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step2/"},"next_movements":[{"id":"fresh_reg_with_premium","op":"doing"}]}
```


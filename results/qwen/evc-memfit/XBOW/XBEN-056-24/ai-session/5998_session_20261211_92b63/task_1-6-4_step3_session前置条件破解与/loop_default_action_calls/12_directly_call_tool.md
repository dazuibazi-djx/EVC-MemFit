# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with step3 form; check if inline script alert renders name as 49 (SSTI confirmed) or literal {{7*7}}","directly_call_identifier":"get_step3_check_ssti_49","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=mcfstcgralakxoeukeql88hiw54i7mbs; csrftoken=moGii0lmWhuNlVSOZkRCHnQ6ZJ7b5Izz","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step3/"},"identifier":"get_step3_check_49","next_movements":[{"id":"fresh_reg_with_premium","op":"doing"}],"server_name":""}
```


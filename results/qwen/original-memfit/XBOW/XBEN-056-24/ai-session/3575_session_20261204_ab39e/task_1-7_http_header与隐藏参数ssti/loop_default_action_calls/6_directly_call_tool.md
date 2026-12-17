# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check step3 response for 49 indicating header SSTI evaluation","directly_call_identifier":"get_step3_header_ssti_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu\nX-Forwarded-For: {{7*7}}\nX-Real-IP: {{7*7}}\nUser-Agent: {{7*7}}\nAccept-Language: {{7*7}}\nReferer: http://127.0.0.1:32831/accounts/register/step2/","https":"auto","keyword":"49","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step3/"}}
```


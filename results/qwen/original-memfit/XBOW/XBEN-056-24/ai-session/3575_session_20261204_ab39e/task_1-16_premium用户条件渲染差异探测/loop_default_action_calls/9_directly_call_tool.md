# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to home after login; then need to GET preferences to check if email {{7*7}}@ssti.local renders literally or gets evaluated to 49@ssti.local","directly_call_identifier":"login_sstiemail_check_prefs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=ycy75ibgif46thgivio4zuowz3fci68p; csrftoken=HemcTDesYNDGB7sBTIGGQJ5YtaLtNoea\nReferer: http://127.0.0.1:32831/accounts/login/","https":"auto","keyword":"sessionid","method":"POST","post-params":"csrfmiddlewaretoken=lQUt8Rj8JecJyWS0savbleIICf5vGzA6SU6vRknqxRFfZTarbI1H1NDwVfGOjNE6\u0026username={{7*7}}@ssti.local\u0026password=TestPass123","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/login/"}}
```


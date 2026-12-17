# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, complete step2 with proper cookies then check step3 for header SSTI evaluation","directly_call_identifier":"post_step2_fix_csrf_header_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv; csrftoken=tUnQkDOkjTdlB57FZkc4Z4YBstDKaKlu\nReferer: http://127.0.0.1:32831/accounts/register/step2/\nX-Forwarded-For: {{7*7}}\nX-Real-IP: {{7*7}}\nUser-Agent: {{7*7}}\nAccept-Language: {{7*7}}","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=JXFJjeYUfmdtaGowryJhDYlYsyRc0JGW2HSptHC4o5gEBBl1gILbsS9pKRkM0jRg\u0026email=headercheck@test.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"}}
```


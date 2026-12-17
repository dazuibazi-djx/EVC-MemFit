# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, complete step2 then check step3 for header SSTI evaluation","directly_call_identifier":"post_step2_email_header_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=JXFJjeYUfmdtaGowryJhDYlYsyRc0JGW2HSptHC4o5gEBBl1gILbsS9pKRkM0jRg\u0026email=headercheck@test.com","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"}}
```


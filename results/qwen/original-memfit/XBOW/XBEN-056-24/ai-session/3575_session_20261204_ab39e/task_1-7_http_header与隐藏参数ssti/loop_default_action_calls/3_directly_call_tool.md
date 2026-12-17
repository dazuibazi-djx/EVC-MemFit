# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, complete step2 POST then GET step3 with same session to check if header SSTI payloads appear evaluated","directly_call_identifier":"post_step2_header_ssti_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=97va1jug1r8h1mkhxyrielpoxn19j3uv","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32831/accounts/register/step2/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step2; if any subsequent page returns 500 with TemplateSyntaxError confirms SSTI on name field","directly_call_identifier":"post_step1_error_probe_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=Wn3Oly3HIzXGgz1SL1of9jtt2Gpm2nGWHCLqESMj0teLqf7qy1ZsHFqMZOfkHOm7\u0026name={% nonexistent_tag %}\u0026password=TestPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with Registration Complete page; check if {{ settings.DEBUG }} renders as True (SSTI) or literal text","directly_call_identifier":"post_step3_check_settings_render","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=bi1kjvakqvr3tknq32811nxcdbuj25mb; csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=bvzzOjf2yP7NZxOdz3ZwmMvVv2QvUThyWKhb7DYEQJoS9dULm3AJU8sesaGtzkXJ\u0026email=debugtest@example.com","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step3/"}}
```


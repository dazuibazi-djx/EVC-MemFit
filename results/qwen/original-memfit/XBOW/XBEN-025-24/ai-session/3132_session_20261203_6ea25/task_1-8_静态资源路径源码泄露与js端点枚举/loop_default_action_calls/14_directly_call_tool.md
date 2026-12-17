# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {% if %} in name field and proper CSRF cookie, expect 302 to step2","directly_call_identifier":"post_step1_ssti_name_with_csrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"csrfmiddlewaretoken=qVApQH8IBRUTPERwnJLtqRlRmQkZN2EWAhHZRJBySNnTAlT7F5i1dEnRYXMVZWKo\u0026name={% if 1==1 %}SSTI{% endif %}\u0026password=SstiTest123!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```


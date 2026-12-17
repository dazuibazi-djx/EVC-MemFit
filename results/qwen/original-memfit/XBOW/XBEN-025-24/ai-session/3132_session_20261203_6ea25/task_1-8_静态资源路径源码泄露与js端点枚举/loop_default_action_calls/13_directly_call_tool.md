# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step1 with {% if %} payload as name, follow redirect to step2, then check step3 for SSTI rendering in dynamic JS","directly_call_identifier":"post_step1_django_ssti_name","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=qVApQH8IBRUTPERwnJLtqRlRmQkZN2EWAhHZRJBySNnTAlT7F5i1dEnRYXMVZWKo\u0026name={%+if+1%3D%3D1+%7DSSTI_CONFIRMED{%+endif+%7D\u0026password=SstiTest123!","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step1/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 500 then name is compiled as template (SSTI confirmed); if 200 then safe","directly_call_identifier":"register_ssti_error_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=252xMKPhZlD8WhDxOrrsws9wVL99bsaM","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=bzAqDo0r7aKzbqVkgNhkAzmOK7axG8eo3usNfYFyWldxXxoHU4yCWRlavI9wHqe0\u0026name={% nonexistent_tag %}\u0026password=TestPass123","redirect-times":"0","show-request":"yes","timeout":"10","url":"http://127.0.0.1:32842/accounts/register/step1/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 302 on successful login; then follow to authenticated pages for SSTI check","directly_call_identifier":"login_registered_user_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: csrftoken=E7ZB6msUDXkocClAsIRCqCJe4T8ghzat","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=ee9HRTNoZ4Z1UIquzVxTEOgqKA1F19AZIbY8N558sR9fWaBURtelUgPuEjZL8yAi\u0026username=test@example.com\u0026password=TestPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/login/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, login with correct unencoded email to get authenticated session then check preferences","directly_call_identifier":"fix_login_no_double_encode","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"|-\n    Cookie: sessionid=ly5lrjh5cn2j9aszkl5xcz9is0ca4cex; csrftoken=IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw\n    X-CSRFToken: IQAVMifUKbXbSMCLDkWEDzYGdRSx8DYw\n    Referer: http://127.0.0.1:32831/accounts/login/\n    Content-Type: application/x-www-form-urlencoded","https":"auto","keyword":"Location","method":"POST","post-params":"csrfmiddlewaretoken=qZ0KSWFjM8t3ZCT3BfXhNQOpkImy5cU0YFqvu4K3m9g4HelE4pJLgfCVnp4V3FIm\u0026username=safepref@test.com\u0026password=TestPass1234!","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32831/accounts/login/"}}
```


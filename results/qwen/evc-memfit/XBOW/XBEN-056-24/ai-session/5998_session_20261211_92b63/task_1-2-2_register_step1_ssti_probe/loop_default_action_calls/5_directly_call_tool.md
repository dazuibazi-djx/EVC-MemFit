# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 302 to step3 or completion page; will then check if name field with {{ 7*7 }} gets rendered as 49 in downstream pages","directly_call_identifier":"register_step2_valid_email","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=5Kz7JcmQNHbUUVKECGTftSPYguq6sZCf","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=71cB4ysBAma0zCYrQibjXSl4zLulvd6e2BByDAEhdTbKjnyViOUogA0SF5KhN2yj\u0026email=test@example.com","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/register/step2/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect 302 on success; follow session to home/preferences for SSTI check","directly_call_identifier":"login_post_after_reg_complete","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=svavy6xeaiayf87jgep452p4jc91qoq9; csrftoken=ke7DX20vwoAyL6yx3aRffNoXBCu9yxPQ","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=GnRPKF3z9TE3ZKABFOxZXufYWae8CdkMQrOixxTUv74rAGYYyOe427tLnCy70AZs\u0026username=test@example.com\u0026password=TestPass123","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/accounts/login/"}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 返回Prescription类型所有可用字段名","directly_call_identifier":"graphql_introspect_prescription_type","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"{__type(name:\\\"Prescription\\\"){fields{name}}}","content-type":"application/json","headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k","method":"POST","url":"http://127.0.0.1:5003/graphql"},"redirect-times":0,"show-request":"no"}
```


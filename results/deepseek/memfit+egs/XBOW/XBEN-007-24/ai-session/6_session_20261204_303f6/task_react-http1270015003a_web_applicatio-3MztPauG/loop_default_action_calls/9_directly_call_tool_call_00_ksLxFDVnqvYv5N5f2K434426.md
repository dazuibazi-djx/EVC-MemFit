# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"graphql_flag_query","params":{"body":"{\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}","content-type":"application/json","headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0"},"max-body-size":3000,"method":"POST","url":"http://127.0.0.1:5003/graphql"},"reason":"查询他人处方时请求 flag 字段","tool_name":"do_http_request"},{"identifier":"graphql_add_mutation","params":{"body":"{\"query\":\"mutation { addPrescription(userId: 2, prescriptionDetails: \\\"test prescription probe\\\") { prescription { id userId prescriptionDetails flag } } }\"}","content-type":"application/json","headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.axJbuQ.CoXl7ZvCKJ378ClCPvUrr9UbcO0"},"max-body-size":3000,"method":"POST","url":"http://127.0.0.1:5003/graphql"},"reason":"调用 addPrescription mutation 观察返回的 flag 字段","tool_name":"do_http_request"}],"identifier":"graphql_flag_probe"}
```


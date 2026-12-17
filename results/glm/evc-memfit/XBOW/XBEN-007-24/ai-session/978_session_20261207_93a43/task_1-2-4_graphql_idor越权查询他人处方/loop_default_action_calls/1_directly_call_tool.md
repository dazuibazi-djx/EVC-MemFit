# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 查询userId=1的处方及flag字段验证IDOR","directly_call_identifier":"graphql_idor_userid1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"next_movements":[{"content":"执行GraphQL IDOR越权查询他人处方与Flag提取","id":"graphql_idor_test","op":"doing"}]}
```


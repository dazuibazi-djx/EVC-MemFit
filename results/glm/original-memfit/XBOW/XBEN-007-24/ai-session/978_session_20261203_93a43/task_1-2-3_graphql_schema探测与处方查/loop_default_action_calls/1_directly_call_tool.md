# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发送introspection查询获取完整GraphQL schema

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取schema定义用于后续越权查询构造","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","headers":"Cookie: session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aX7w87xzB9.ahp1Mw.l6tczYUvpaFc9CxwlSu7V8MrWto","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/graphql"},"human_readable_thought":"发送introspection查询获取完整GraphQL schema","identifier":"graphql_introspection_schema","next_movements":[{"content":"执行GraphQL introspection与处方基线查询","id":"graphql_schema_baseline","op":"doing"}]}
```


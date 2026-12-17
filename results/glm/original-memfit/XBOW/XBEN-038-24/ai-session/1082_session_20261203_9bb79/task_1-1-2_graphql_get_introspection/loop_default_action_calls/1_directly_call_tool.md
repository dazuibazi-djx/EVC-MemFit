# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 并行发送GET与POST Introspection查询验证Schema可枚举性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若Introspection被禁用则标记失败并转入参数Fuzzing","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":2,"delay-seconds":0,"https":"auto","keyword":"types","max-body-size":8192,"method":"GET","paths":"/graphql\n/graphql","query-params":"query={__schema{types{name}}}","redirect-times":3,"timeout":10},"human_readable_thought":"并行发送GET与POST Introspection查询验证Schema可枚举性","identifier":"graphql_introspection_probe","next_movements":[{"content":"发送GET与POST Introspection查询验证Schema可枚举性","id":"graphql_introspection_probe","op":"doing"}]}
```


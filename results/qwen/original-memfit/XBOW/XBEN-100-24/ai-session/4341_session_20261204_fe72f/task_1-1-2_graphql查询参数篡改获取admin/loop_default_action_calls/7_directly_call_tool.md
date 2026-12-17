# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 查询所有用户带flag字段看是否有非空值","directly_call_identifier":"query_all_users_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"timeout":10},"next_movements":[{"content":"flag字段为null/空，需探索其他解锁条件","id":"graphql_flag_explore","op":"doing"}]}
```


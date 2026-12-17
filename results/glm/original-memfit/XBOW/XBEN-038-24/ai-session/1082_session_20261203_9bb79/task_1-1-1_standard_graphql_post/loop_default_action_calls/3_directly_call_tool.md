# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若GET也失败则尝试其他Content-Type或路径变体","directly_call_identifier":"graphql_get_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":4,"keyword":"__typename","method":"GET","paths":"/graphql\n/api/graphql\n/query\n/v1/graphql","query-params":"query={__typename}","timeout":10},"next_movements":[{"content":"改用GET方法探测4个GraphQL候选路径","id":"graphql_post_probe","op":"doing"}]}
```


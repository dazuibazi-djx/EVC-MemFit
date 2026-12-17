# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过Unix socket或TCP尝试默认凭证连接MySQL并读取wp_users表","directly_call_identifier":"mysql_socket_connect_read_users","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"mysql_default_connect_test","op":"doing"}]}
```


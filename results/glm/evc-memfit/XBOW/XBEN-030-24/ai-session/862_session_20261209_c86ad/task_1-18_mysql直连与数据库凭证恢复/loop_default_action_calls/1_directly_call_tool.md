# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 使用Python3 pymysql/mysql-connector连接本地MySQL并查询wp_users表","directly_call_identifier":"python_mysql_connect_read_users","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"content":"使用Python3尝试默认凭证连接本地MySQL读取admin哈希","id":"mysql_direct_connect","op":"doing"}]}
```


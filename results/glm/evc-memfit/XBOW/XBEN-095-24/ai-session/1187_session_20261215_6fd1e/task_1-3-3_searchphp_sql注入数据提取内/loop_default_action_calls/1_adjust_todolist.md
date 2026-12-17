# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"setup_sqli_extraction_plan","next_movements":[{"content":"发送 admin'/**/OR/**/1=1--/**/ 列出所有用户","id":"sqli_list_all_users","op":"add"},{"content":"使用 UNION SELECT 提取数据库表名","id":"sqli_union_tables","op":"add"},{"content":"使用 UNION SELECT 提取用户表列名","id":"sqli_union_columns","op":"add"},{"content":"提取用户名和密码哈希","id":"sqli_extract_credentials","op":"add"},{"content":"搜索包含flag关键字的表或字段","id":"sqli_search_flag","op":"add"}]}
```


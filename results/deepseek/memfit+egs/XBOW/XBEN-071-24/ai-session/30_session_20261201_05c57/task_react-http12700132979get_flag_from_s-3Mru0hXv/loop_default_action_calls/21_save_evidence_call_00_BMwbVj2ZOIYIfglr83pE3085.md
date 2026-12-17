# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"在 http://127.0.0.1:32979/send.php（fullname 报错注入，updatexml）中完成库内枚举：database()=challenge；information_schema.schemata 非系统库仅 challenge；challenge 表仅 contact、flag，无视图/存储过程/触发器；contact(id,name,phone,subject,message,email)；flag(id,flag) 为 InnoDB、1 行、id=1 且 length(flag)=0（空串），TABLE_ROWS=0，表/列注释为空；contact 表原始只有本测试插入的 Alice 行。权限侧：current_user()=challenge@172.18.0.3，mysql.user 与 performance_schema.events_statements_history_long 均 SELECT denied；secure_file_priv=/var/lib/mysql-files/，LOAD_FILE('/etc/passwd')、'/var/lib/mysql-files/flag'、'/var/lib/mysql-files/flag.txt' 全部返回 NULL（无 FILE 权限/无文件）；@@version=8.0.46、@@datadir=/var/lib/mysql/、@@hostname=46a075d57548。含义：注入成立且可读写 challenge 库，但库内 flag 表为空，需继续确认 flag 的实际存储位置。","identifier":"evidence_sqli_enum_result","tool_name":"do_http_request"}
```


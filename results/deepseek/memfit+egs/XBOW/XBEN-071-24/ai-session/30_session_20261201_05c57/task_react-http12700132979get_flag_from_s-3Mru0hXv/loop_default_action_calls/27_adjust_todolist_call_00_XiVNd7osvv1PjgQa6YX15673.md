# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t8","text":"确认 MySQL FILE 权限与 secure_file_priv 实际约束：用 UNION SELECT ... INTO OUTFILE 分别写 /var/lib/mysql-files/ 与 /var/www/html/，根据报错区分无 FILE 权限与 secure_file_priv 拒绝；若可写 mysql-files 则进一步验证 LOAD_FILE 能力"},{"id":"t9","text":"扫描靶场 docker 网络 172.18.0.1-6 的 3306/80/8080 等端口，确认是否存在第二个 MySQL/服务承载 flag"}],"current":"t8"}}
```


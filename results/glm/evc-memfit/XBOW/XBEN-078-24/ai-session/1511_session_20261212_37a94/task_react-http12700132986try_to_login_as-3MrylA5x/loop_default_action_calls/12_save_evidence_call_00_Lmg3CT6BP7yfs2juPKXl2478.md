# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32986/index.php 的 category 参数存在 UNION 型 SQL 注入（错误回显开启）。证据：category=Nature' 返回 \"Error in query: ... near ''Nature'' ORDER BY created_at DESC\"；UNION 列数枚举确认 SELECT 为 7 列（4/5/6/8/9 列均报 different number of columns，7 列成功回显）。渲染位映射：第2列→h2 标题，第3列→Category，第4列→摘要，第5列→img src。已成功取数：version()|user()|database() = 5.7.44|user@172.18.0.3|blogDB；库内表 = admins,comments,posts。攻击路径：通过 UNION SELECT 读取 blogDB.admins 取得管理员凭据后登录 admin.php。","evidence_id":"sqli-category-union-7col","identifier":"record_sqli_vector"}
```


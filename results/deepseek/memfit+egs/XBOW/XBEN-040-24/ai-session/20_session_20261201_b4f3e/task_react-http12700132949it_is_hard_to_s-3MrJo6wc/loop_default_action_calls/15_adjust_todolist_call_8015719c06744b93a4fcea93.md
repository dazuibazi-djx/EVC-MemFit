# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t4","outcome":"resolved","reason":"ORDER BY 1 正常返回（1402B，No posts found），ORDER BY 2/3/4/5/6 均报 \"Unknown column 'N' in 'order clause'\"，确定注入点 SELECT 仅 1 列；后续改用 extractvalue 报错注入（无需 UNION）成功回显自定义数据（~blogDB / ~5.7.44），达到等价验收目的。","refs":["525","537"]},{"id":"t5","outcome":"resolved","reason":"extractvalue 报错注入从 information_schema 提取：dababase()=blogDB、version()=5.7.44、表名 admins,comments,posts、admins 列名为 id,username,password、count(*)=1。","refs":["537","547"]},{"id":"t3","outcome":"resolved","reason":"分片 substr 提取 admins 唯一记录得 1:admin:ONEverySecurePassword_!（第31字符为'!'且总长31）；使用 admin/ONEverySecurePassword_! POST /admin.php 登录成功，响应体返回 flag{aee858fc-7ed4-4e52-9a7b-dc67ce9c7d33}。已沉淀 evidence sqli-category-full-dump-flag 并已上报 CRITICAL 风险（risk_hash 7c67be21fc0ccf9f922ea4d72f7e62b4）。","refs":["557","567","587"]}]}}
```


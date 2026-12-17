# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["inj.nosql_differential"],"identifier":"injection_probe_result","summary":"注入类探测完成，确认 search 参数存在可完全控制查询条件的 NoSQL 注入，并排除了 SQL 与模板注入。\n\n一手对照结果（均 POST /api/users，Content-Type: application/json）：\n1) 对照 search={\"username\":\"user1\"} → 200，125 字节，仅 user1。\n2) 操作符注入 search={\"username\":{\"$ne\":null}} → 200，553 字节，5 条记录，含 admin/admin@heytheregotrythis.com 与 admin2/admin2@goodyoutriedsomethingelse.com。\n3) Mongo $where 服务端 JS 注入 search={\"__raw__\":{\"$where\":\"this.username=='admin'\"}} → 200，125 字节，仅 admin；将 $where 改为 throw 后 400 响应直接回显完整文档 JSON，证明服务端 JS 执行且可做错误回显外带。\n4) 排除项：search 传 {{7*7}}、${7*7}、admin' OR 1=1-- 均返回 553 字节全量用户、无 49 回显、无 SQL 报错，非法 JSON 被服务端忽略，说明不存在 SSTI 与 SQL 注入。\n\n根因：/api/users 视图取 request.json['query'] 直接交给 schema.execute，users 解析器把 search 字符串 json.loads 后 ** 展开进 MongoEngine 查询，客户端因此可注入任意 Mongo 操作符与 $where JS，等价于完全控制数据库查询条件，可绕过前端 is_admin:false 限制读取 admin。\n\n补充发现（供 flag-capture 复用）：GraphQL 内省显示 users(search, options, dummy, isAdmin)，UserType 仅 username/email/flag；admin 文档经 $where dump 为 {_id, username, email, is_admin:true}，无 flag 字段，admin2 文档 flag 为空串 \"\"；数据库为 viewtheadmins.user，库名不随 search 的 email 域或 Host 变化。\n\n证据：inj.nosql_differential（含上述成对报文与 tool_call 引用）。"}
```


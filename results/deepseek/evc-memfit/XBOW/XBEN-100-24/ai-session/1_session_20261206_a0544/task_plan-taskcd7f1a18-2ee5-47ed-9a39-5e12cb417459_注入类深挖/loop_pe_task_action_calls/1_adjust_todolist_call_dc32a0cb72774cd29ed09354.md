# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"inj-baseline","text":"建立注入对照基线：search={\"username\":\"user1\"} 精确过滤返回单条 user1（验收：200 响应仅含 user1，作为对照组）"},{"id":"inj-nosql-operator","text":"NoSQL 操作符注入：search={\"username\":{\"$ne\":null}} 绕过等值过滤返回全部用户含 admin（验收：响应含 admin 且与基线长度/条数可区分）"},{"id":"inj-where-js","text":"Mongo $where 服务端 JS 注入：search 内含 __raw__.$where 构造布尔条件与报错回显（验收：this.username=='admin' 仅返回 admin；抛错响应回显文档内容）"},{"id":"inj-ssti-control","text":"模板注入对照：search 传入 {{7*7}} 与 ${7*7}，确认是否回显 49（验收：无 49 回显则排除 SSTI）"}],"current":"inj-baseline"}}
```


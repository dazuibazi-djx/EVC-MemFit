# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t2-baseline","text":"重放前端默认过滤（search 含 is_admin:false 与 @heytheregotrythis.com 正则）作为基线，确认默认响应不含 admin（验收：200 响应仅返回非 admin 用户）"},{"id":"t2-bypass-empty","text":"用 search=\"{}\" 空过滤绕过 is_admin 限制，取得含 admin 的响应（验收：响应 body 含 admin 记录，作为 admin-record-exposure 证据）"},{"id":"t2-schema","text":"对 /api/users 发 GraphQL 内省查询，枚举 users 字段与参数，寻找 flag/password 等可读字段（验收：得到字段清单或明确报错）"},{"id":"t2-isadmin-true","text":"用 search={\"is_admin\": true} 定向查询管理员记录，验证过滤条件可被客户端任意指定（验收：响应仅返回 admin 账号）"}],"current":"t2-baseline"}}
```


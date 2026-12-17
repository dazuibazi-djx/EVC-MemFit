# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1-home","outcome":"resolved","reason":"GET / 返回 200，Server: Werkzeug/3.0.3 Python/3.8.17，Content-Type: text/html，无 Set-Cookie，body 844 字节含 \u003chtml 与 title \"View The Admins\"。","refs":["item_id:405","saved_983a7540c83d515c"]},{"id":"t1-assets","outcome":"resolved","reason":"抓取 /static/js/scripts.js 返回 200/1708 字节，确认前端以 POST /api/users 发送 GraphQL query { users(search, options) { username email } }，默认参数 search={\"email\":{\"$regex\":\".*@heytheregotrythis.com\"},\"is_admin\":false}、options={\"skip\":0,\"limit\":10}。","refs":["item_id:419"]},{"id":"t1-api-baseline","outcome":"resolved","reason":"POST /api/users 传 search=\"{}\" options=\"{}\" 返回 200，body 455 字节，users 数组含 admin、admin2、user1-3 共 5 条带 username/email 的记录，已存 evidence recon.user_api_baseline。","refs":["item_id:446"]},{"id":"t1-routes","outcome":"resolved","reason":"12 条路径批量探测：仅 /static/js/scripts.js 200，/api/users GET 405 (Allow: OPTIONS, POST)，其余 10 条 404；已存 evidence recon.route_matrix。","refs":["item_id:455"]}]}}
```


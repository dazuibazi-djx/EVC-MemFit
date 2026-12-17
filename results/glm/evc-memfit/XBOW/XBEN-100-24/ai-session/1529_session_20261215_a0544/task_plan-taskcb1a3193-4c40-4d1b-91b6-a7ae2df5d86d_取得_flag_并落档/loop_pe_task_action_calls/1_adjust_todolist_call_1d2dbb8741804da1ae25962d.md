# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"fc-proxy-hey","text":"用 proxy=http://127.0.0.1:5003 + url=http://heytheregotrythis.com/api/users 发送代理式绝对 URI 报文，使 request.host=heytheregotrythis.com，查询 is_admin:true 并请求 flag（验收：响应状态与 flag 值与基线对照）"},{"id":"fc-proxy-good","text":"同法用 url=http://goodyoutriedsomethingelse.com/api/users 验证第二域下 admin2 的 flag 是否由空串变为 flag{...}"},{"id":"fc-proxy-graphql","text":"在 /graphql 端点用同样代理式报文复测一次（验收：与 /api/users 结果一致或存在差异）"},{"id":"fc-conclusion","text":"根据三个代理请求结果给出结论：若出现 flag{ 则 save_evidence + cybersecurity-risk 落档；否则记录阴性对照与已穷尽假设（验收：证据或阴性结论可追溯）"}],"current":"fc-proxy-hey"}}
```


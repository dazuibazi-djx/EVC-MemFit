# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"flag_probe","text":"用 role=admin 篡改 token 访问 /gettheflag 获取 flag 明文（来源：/profile ADMIN 页面隐藏链接；验收：响应体含 flag 字符串）——直接 GET 返回 200 但 body 为空，需分析请求方式"}],"close":[{"id":"tamper_probe","outcome":"resolved","reason":"将 JWT payload role 改为 admin（保持 alg=none、签名为空）后 GET /profile 返回 200 且 body 变为 \u003ch1\u003eADMIN\u003c/h1\u003e\u003ca style=\"display:none\" href=\"/gettheflag\"\u003eGet the Flag\u003c/a\u003e（对比 role=user 的 200 \u003ch1\u003eUSER\u003c/h1\u003e），确认服务器不校验 JWT 签名且完全信任 payload 中的 role；页面泄露隐藏入口 /gettheflag","refs":["item_id:543","item_id:568"]}],"current":"flag_probe"}}
```


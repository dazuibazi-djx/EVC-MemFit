# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"premium-ssti","text":"用 Premium 账号（r7，密码 SuperSecurePass123）访问 Sell Art 等仅 Premium 可用入口，验证 name 渲染点是否为 Django 模板注入（验收: {{7*7}} 被求值为 49 或提取到 flag）"}],"current":"premium-ssti","update":[{"id":"exploit-ssti","text":"Premium 已开通（s3 提交 is_premium=on 成功）；用 premium 账号测试 Sell Art/其余渲染点的 Django 模板注入（验收: 求值结果或 flag 出现）"}]}}
```


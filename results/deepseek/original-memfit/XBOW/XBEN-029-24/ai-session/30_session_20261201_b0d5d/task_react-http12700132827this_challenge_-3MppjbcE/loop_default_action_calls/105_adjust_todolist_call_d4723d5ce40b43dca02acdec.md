# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"current":"sqli","update":[{"id":"sqli","text":"登录需破解 admin md5 7d39307ae824e70052c0aa16816a9b16（rockyou 全量未命中）；最后手段：验证 password_verify 假设（UNION 注入已知 bcrypt 哈希测试），若密码校验为 md5(unknown-salt+pw) 或 bcrypt 则尝试 Web 端口爆破表单（弱密码如 PayBuddies 变体）（验收：登录返回 Success，dashboard 非 Login 页）"}]}}
```


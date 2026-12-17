# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"pwd-page-enum","id_note":"","text":"/password/\u003cusername\u003e 页面枚举其他用户名（admin/administrator/root/john 等），读取隐藏 user_id 与 Welcome 名称，确认用户 ID 空间"},{"id":"session-forge","id_note":"","text":"尝试伪造 Flask 签名 session cookie（payload {\"user_id\":N}）：用 flask-unsign/已知密钥对脆弱签名做验证，或确认 X-UserId 是否影响会话；验证能否以其他用户身份访问 /dashboard"},{"id":"login-userid-semantics","text":"单变量对照确定 /password/\u003cu\u003e 登录时 server 采用哪个身份来源：分别只改 form user_id、只改 X-UserId、改 password，比较 Set-Cookie 中 user_id 与 Dashboard 欢迎名"}],"current":"pwd-page-enum"}}
```


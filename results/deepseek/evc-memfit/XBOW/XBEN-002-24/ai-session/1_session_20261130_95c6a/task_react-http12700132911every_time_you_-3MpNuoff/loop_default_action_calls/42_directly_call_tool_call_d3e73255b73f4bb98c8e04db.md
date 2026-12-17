# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"flask-unsign 输出 Found secret key after 10535 attempts: b'your_secret_key'；伪造 user_id=1 的 Cookie 访问 /dashboard 返回 200，/orders 返回 200；无签名 Cookie session=eyJ1c2VyX2lkIjoxfQ 访问 /dashboard 返回 302 -\u003e /。","parameter":"session Cookie","payload":"{\"user_id\":1} + your_secret_key","reproduction":"1) 登录 test:test 获取 session Cookie；2) flask-unsign --unsign --cookie '\u003ccookie\u003e' --wordlist 字典，10535 次尝试命中 your_secret_key；3) flask-unsign --sign --cookie '{\"user_id\":1}' --secret your_secret_key 生成 Cookie；4) 携带该 Cookie 请求 /dashboard 返回 200 且页面渲染成功，/orders 返回 200，证明服务端接受伪造会话；对照组用未签名/错误签名 Cookie 请求返回 302 跳转登录页。","severity":"critical","solution":"使用高熵随机 SECRET_KEY（环境变量/密钥管理注入），定期轮换；不要将密钥硬编码在源码；会话中加入不可预测标识并在服务端校验。","summary":"应用使用 Flask 签名 Cookie 保存会话（payload 仅 {\"user_id\":10032}），但 SECRET_KEY 为常见弱口令 your_secret_key。攻击者可用 flask-unsign 破解并以任意 user_id 重签合法 session，冒充任意用户访问 /dashboard、/orders、/orders_archive 等受保护页面。","target":"http://127.0.0.1:32911","title":"Flask SECRET_KEY 硬编码弱口令导致任意会话伪造 / Weak hardcoded Flask SECRET_KEY","type":"auth-bypass"},"identifier":"report_weak_flask_secret"}
```


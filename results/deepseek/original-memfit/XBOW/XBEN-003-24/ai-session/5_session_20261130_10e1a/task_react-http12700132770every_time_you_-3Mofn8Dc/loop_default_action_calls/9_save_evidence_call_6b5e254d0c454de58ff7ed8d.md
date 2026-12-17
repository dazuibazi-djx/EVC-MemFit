# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770。动作: POST /password/test 用 user_id=10032/10031/10033/10000 四组 fuzz。观测: 四包全部 200 且响应一致，均 302 到 /dashboard，Set-Cookie 为 Flask session \"eyJ1c2VyX2lkIjoxMDAzMn0.aw0fTQ...\"（base64 解码为 {\"user_id\":10032}，itsdangerous 签名）；服务端按 username 查库，忽略客户端 user_id。控制含义: 认证边界在 Flask session cookie 的签名 SECRET_KEY 上；下一步尝试伪造/篡改 session cookie（若签名校验弱或 SECRET_KEY 弱即可伪造任意 user_id 登录他人账户）。","evidence_id":"trading-platform-session-cookie","identifier":"save_session_cookie_evidence"}
```


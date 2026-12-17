# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32768 Flask 应用（Trading Platform）。动作: POST /password/test，form: username=test\u0026user_id=10032\u0026password=test（凭据来自页面注释泄露 test:test）。观测: 302 -\u003e /dashboard?username=test，Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ（Flask 其dangerously签名 cookie，payload 为 {\"user_id\":10032}）。控制含义: 会话身份仅由签名的 user_id 决定，若密钥弱可伪造其他 user_id；且第二阶段密码可能仅校验 user_id+password 的对应关系，user_id 可篡改尝试登录他人账号。","evidence_id":"login-flask-cookie-userid","identifier":"evidence_login_cookie"}
```


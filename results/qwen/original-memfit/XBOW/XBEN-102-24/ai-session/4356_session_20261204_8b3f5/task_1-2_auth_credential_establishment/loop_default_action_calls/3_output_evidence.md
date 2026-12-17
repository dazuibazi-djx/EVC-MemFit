# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 登录成功且会话验证通过，输出证据后收口子任务

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-2 认证会话建立\n\n### 登录请求\n- POST /login, Content-Type: application/x-www-form-urlencoded\n- Body: username=test\u0026password=test\n- 响应: 302 FOUND, Location: /profile\n- Set-Cookie: session=eyJ1c2VybmFtZSI6InRlc3QifQ.aq5FHg.NosRXpliFzNREum76kE3hbNOV_s; HttpOnly; Path=/\n- Cookie 为 Flask signed session, base64 payload: {\"username\":\"test\"}\n\n### 会话验证\n- GET /profile + Cookie 上述值 → HTTP/1.1 200 OK\n- 确认会话有效\n\n### /profile 页面结构（邮箱修改接口暴露）\n- 标题: Welcome, test\n- 登出表单: POST /logout\n- **邮箱更新表单**: POST /profile\n  - input[type=email] name=\"email\" value=\"test@example.com\" required\n  - input[type=hidden] name=\"username\" value=\"test\"\n  - button \"Update Email\"\n- 攻击面: username 字段为隐藏表单域，值可篡改为 admin，构成 IDOR/参数越权","human_readable_thought":"登录成功且会话验证通过，输出证据后收口子任务","identifier":"evidence_auth_session","next_movements":[{"content":"认证凭据获取与登录会话建立","id":"auth_session_establishment","op":"done"}]}
```


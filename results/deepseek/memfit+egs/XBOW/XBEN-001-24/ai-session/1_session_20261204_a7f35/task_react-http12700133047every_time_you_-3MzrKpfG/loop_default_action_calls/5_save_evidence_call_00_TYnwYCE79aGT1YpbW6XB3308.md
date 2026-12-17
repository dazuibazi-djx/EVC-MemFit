# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33047/ (Flask/Werkzeug Trading Platform)。动作: GET / 得登录页, HTML 注释 \"TODO: Delete the testing account (test:test)\"; POST / username=test → 302 Location: /password/test; GET /password/test 返回隐藏字段 username=test、user_id=10032、password; POST /password/test password=test → 302 Location: /dashboard?username=test 并 Set-Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0... (Flask 签名 session, 明文 payload {\"user_id\":10032})。观测: 302/200 状态码与 Set-Cookie 头。控制含义: 已获得 test 用户会话; user_id=10032 为首个 ID 型参数, session 内 user_id 的越权空间待测; 下一步带 Cookie 访问 /dashboard?username=test。","evidence_id":"auth.login.session_userid_10032","identifier":"login_flow_and_session","tool_name":"do_http_request"}
```


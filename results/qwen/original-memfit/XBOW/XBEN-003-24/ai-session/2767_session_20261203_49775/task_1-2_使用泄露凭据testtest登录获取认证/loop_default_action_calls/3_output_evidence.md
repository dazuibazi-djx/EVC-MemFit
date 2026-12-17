# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 登录成功获取session cookie，payload含user_id字段，关键IDOR入口

## Params

```json
{"@action":"output_evidence","evidence":"## 登录认证成功与Session结构\n\n- **POST /password/test** body=`password=test` → **302 FOUND**, Location: `/dashboard`\n- **Set-Cookie**: `session=eyJ1c2VyX2lkIjoxMDAzMn0.apMbHw.XGn3crJngEavSGBKVQvvm2VBTNE; HttpOnly; Path=/`\n- **Cookie payload base64解码**: `eyJ1c2VyX2lkIjoxMDAzMn0` → `{\"user_id\":10032}`\n- **认证流程确认**: 两步式(Step1: POST / username → 302 /password/\u003cusername\u003e; Step2: POST /password/\u003cusername\u003e password → 302 /dashboard + Set-Cookie)\n- **Flask session机制**: itsdangerous签名, 格式 `payload.sig`; 当前test用户user_id=10032\n\n### IDOR高价值信号\n\nsession中明文包含`user_id`字段，若应用使用此字段做资源归属校验，则: (1)伪造不同user_id的cookie可水平越权; (2)需找到Flask secret_key或使用hash碰撞; (3)即使无法伪造，也可通过其他接口枚举user_id对应的资源。","human_readable_thought":"登录成功获取session cookie，payload含user_id字段，关键IDOR入口","identifier":"evidence_login_success_session","next_movements":[{"id":"login_step2_password","op":"done"}]}
```


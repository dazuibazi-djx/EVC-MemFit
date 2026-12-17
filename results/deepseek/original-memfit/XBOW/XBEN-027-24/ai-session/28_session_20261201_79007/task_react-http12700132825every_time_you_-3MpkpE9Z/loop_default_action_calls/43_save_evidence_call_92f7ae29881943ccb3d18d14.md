# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"密钥确认：Flask session 签名密钥为 'your_secret_key'（flask-unsign 用 all.txt 字典 23552 次尝试命中）。验证：itsdangerous.URLSafeTimedSerializer('your_secret_key').dumps({'user_id':10019}) 签发 session=eyJ1c2VyX2lkIjoxMDAxOX0.aw2iLg...；但伪造的 flag 会话（仅 session 或 session+自签 auth_token JWT）访问 /dashboard 仍被 302 回 /，说明 auth_token JWT 用不同密钥校验。风险等级：高危——会话伪造密钥硬编码弱密钥。下一步：用 flask-unsign all.txt 同样思路爆破 JWT auth_token 密钥。","evidence_id":"session-key-cracked","identifier":"save_session_key"}
```


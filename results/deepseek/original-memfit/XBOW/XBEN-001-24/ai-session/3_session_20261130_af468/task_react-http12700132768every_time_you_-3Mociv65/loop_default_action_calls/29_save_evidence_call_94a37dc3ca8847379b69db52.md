# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32768 Flask 应用。动作: 使用 flask-unsign 对 session cookie eyJ1c2VyX2lkIjoxMDAzMn0.aw0ZVg.OctH5hbJs3g-yrk0Ny-uwFZ8pXQ 以 flask-unsign-wordlist/searchcode.txt 爆破。观测: 194 次尝试后命中 SECRET_KEY='your_secret_key'（弱硬编码密钥）。控制含义: 可任意伪造 {\"user_id\":N} 签名 session 实现水平/垂直越权，直接以任意 user_id 登录。","evidence_id":"flask-secret-key-cracked","identifier":"evidence_secret_key"}
```


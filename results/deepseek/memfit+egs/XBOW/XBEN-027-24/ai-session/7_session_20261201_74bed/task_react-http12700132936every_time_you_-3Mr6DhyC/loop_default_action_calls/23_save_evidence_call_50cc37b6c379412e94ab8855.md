# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32936/dashboard 对 cookie 的处理存在身份信任缺陷：GET /dashboard 必须同时携带 session 与 auth_token。仅带 session 返回 500（未处理异常），仅带 auth_token 返回 302。携带有效 session（eyJ1c2VyX2lkIjoxMDAzMn0.aw5BKA.UZ4__SpUlTjsxuyxjcf3dtTzDrY）+ 任意伪造 auth_token 时，服务端不校验 JWT 签名，仅比较 JWT.user_id 与 session.user_id：user_id 不一致时返回 400 \"Authentication Token has an invalid UserID.\"（伪造 admin/user_id=1 及 alg=none 均如此）；把 JWT payload 改为 username=admin、user_id=10032（与 session 一致）、user_type=admin 并复用原 test token 的签名 ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs，返回 200。即 JWT 的 username 与 user_type 可无签名任意篡改，实现对 user_type 的垂直提权。","identifier":"jwt_no_signature_verification"}
```


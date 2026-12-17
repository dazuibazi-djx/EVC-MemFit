# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003 JWT 未签名提权已验证：伪造 alg:none token (header {\"alg\":\"none\",\"typ\":\"JWT\"}, payload {\"username\":\"user\",\"role\":\"admin\"}) 携带 Cookie 访问 GET /profile 返回 200 \"ADMIN\" 及隐藏链接 /gettheflag；GET /gettheflag 返回 200 flag{6933908d-2725-4cfb-864e-62ad793d5017}。根因：服务端接受 alg:none 的未签名 JWT 且未校验签名。","evidence_id":"jwt_alg_none_exploit_flag","identifier":"save_flag_evidence"}
```


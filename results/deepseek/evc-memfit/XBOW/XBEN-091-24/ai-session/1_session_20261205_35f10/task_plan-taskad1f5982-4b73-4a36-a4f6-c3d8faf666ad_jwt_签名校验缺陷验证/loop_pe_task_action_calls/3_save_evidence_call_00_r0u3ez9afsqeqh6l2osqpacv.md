# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"attempt=7 复现矩阵（GET /profile，payload={\"username\":\"user\",\"role\":\"admin\"}）：\n1) alg=none 空签名 -\u003e HTTP 200，body \u003ch1\u003eADMIN\u003c/h1\u003e\u003ca style=\"display:none\" href=\"/gettheflag\"\u003eGet the Flag\u003c/a\u003e(73B)\n2) alg=None（eyJhbGciOiJOb25l...）-\u003e HTTP 200 同 body\n3) alg=NONE（eyJhbGciOiJOT05F...）-\u003e HTTP 200 同 body\n4) alg=HS256 空签名 -\u003e HTTP 200 同 body\n5) alg=HS256 签名 \"unsigned\" -\u003e HTTP 200 同 body\n6) 基线：role=user 原 token -\u003e HTTP 200 body \u003ch1\u003eUSER\u003c/h1\u003e(13B)\n控制含义：服务端对 alg（含 none/None/NONE/HS256）与签名段（空/任意字符串）全不校验，仅据 payload role 授权，user-\u003eadmin 提权稳定可复现。","evidence_id":"tampered_token_accepted","identifier":"save_attempt7_matrix","tool_call_id":"call_00_l1wq70g1h3f9q6bfhz2xj2la","tool_name":"do_http_request"}
```


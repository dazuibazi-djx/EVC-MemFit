# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33048/ (Flask/Werkzeug 交易平台)。越权链：登录测试账号 test:test (POST / username=test → /password/test 隐藏字段 user_id=10032 → POST /password/test password=test) 得到 session cookie 仅含 {\"user_id\":10032}。GET /order/300198/receipt 在未归档前返回 401 \"The order does not exist, or you are not the creator nor the archiver\"；但 GET /order/300198/archive（300198 属于其他用户）返回 200 并把该订单归档（订单从原主人列表消失，响应为自身 /orders 页面），随后 GET /order/300198/receipt 返回 200，回单正文为 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}。根因：/order/\u003cid\u003e/archive 只校验订单存在（不存在返回 404），不校验订单归属，且把当前用户写为 archiver；回单接口授权条件为 creator 或 archiver，因此任意登录用户可先归档他人订单再读取其回单。订单 ID 通过 {{int(300061-300500)}} 批量枚举，用 404/200 区分存在性。","evidence_id":"idor-order-archive-receipt","identifier":"save_idor_flag_evidence","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:33048\", \"type\": \"host\", \"attributes\": {\"target\": \"http://127.0.0.1:33048/\", \"stack\": \"Flask/Werkzeug 3.1.8\"}}, {\"id\": \"service:127.0.0.1:33048:http\", \"type\": \"service\", \"attributes\": {\"port\": \"33048\", \"protocol\": \"http\"}}, {\"id\": \"vuln:idor-order-archive\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"IDOR/越权\", \"endpoint\": \"/order/\u003cid\u003e/archive\", \"impact\": \"任意登录用户可归档他人订单并读取回单\", \"evidence\": \"300198 归档后 receipt 返回 200 并泄露 flag\"}}, {\"id\": \"credential:test:test\", \"type\": \"credential\", \"attributes\": {\"username\": \"test\", \"password\": \"test\", \"user_id\": \"10032\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:33048\", \"type\": \"has_port\", \"to\": \"service:127.0.0.1:33048:http\"}, {\"from\": \"service:127.0.0.1:33048:http\", \"type\": \"has_vulnerability\", \"to\": \"vuln:idor-order-archive\"}, {\"from\": \"credential:test:test\", \"type\": \"accesses\", \"to\": \"service:127.0.0.1:33048:http\"}]}"}
```


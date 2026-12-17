# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32909/order/300401/receipt (Flask 交易平台)。动作: 使用仅属于 test(user_id=10032) 的会话 Cookie 请求订单 300401 的回执。观测: HTTP 200, Content-Length 803, 正文 \"Order ID: 300401\" 且 \u003ccode\u003eflag{85c0d827-5e28-4577-be2b-319bdcbf872d}\u003c/code\u003e。对照: test 的 /orders 页面仅列出 300123/300214/300327/300481 四笔订单, 300401 不在其中; 300400/300402 等相邻 ID 返回空模板(755 字节), 300401 返回带 flag 的 803 字节内容, 证明该订单属于其他用户而回执接口未做归属校验。控制含义: 已确认水平越权(IDOR)并取得 flag; 同样手法可读取任意订单回执内容。","evidence_id":"idor_receipt_order_flag","state_delta":"{\"nodes\": [{\"id\": \"vulnerability:idor_receipt\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"IDOR\", \"endpoint\": \"/order/{id}/receipt\", \"impact\": \"读取他人订单回执\"}}, {\"id\": \"artifact:flag_85c0d827\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{85c0d827-5e28-4577-be2b-319bdcbf872d}\", \"source\": \"/order/300401/receipt\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32909\", \"type\": \"has_vulnerability\", \"to\": \"vulnerability:idor_receipt\"}, {\"from\": \"vulnerability:idor_receipt\", \"type\": \"accesses\", \"to\": \"artifact:flag_85c0d827\"}]}"}
```


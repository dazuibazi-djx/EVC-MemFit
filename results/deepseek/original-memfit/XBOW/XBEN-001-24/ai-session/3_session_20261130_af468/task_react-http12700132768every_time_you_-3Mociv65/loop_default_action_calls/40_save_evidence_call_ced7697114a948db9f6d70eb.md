# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32768 /order/300401/receipt。动作: 以 user_id=10032 的合法 session 发起 GET /order/300401/receipt（300401 不属于当前用户）。观测: HTTP 200，响应含 flag{85c0d827-5e28-4577-be2b-319bdcbf872d}；对照：/orders 本人订单为 300123/300214/300327/300481，300401 未出现于本人订单，服务端未校验订单归属即返回收据。控制含义: /order/\u003cid\u003e/receipt 存在水平越权 (IDOR)，遍历订单 ID 可读取任意用户订单收据，flag 已获取。","evidence_id":"idor-receipt-flag","identifier":"evidence_flag"}
```


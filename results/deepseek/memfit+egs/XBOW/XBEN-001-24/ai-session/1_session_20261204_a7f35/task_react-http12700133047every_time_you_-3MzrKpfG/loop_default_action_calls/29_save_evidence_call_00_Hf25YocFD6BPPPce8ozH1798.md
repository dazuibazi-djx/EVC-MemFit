# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:33047/order/300401/receipt (Flask 交易平台)。动作: 携带 test 用户会话 Cookie session=eyJ1c2VyX2lkIjoxMDAzMn0... 发起 GET /order/300401/receipt。观测: HTTP/1.1 200, body 803 字节, 回执 code 字段内容为 flag{85c0d827-5e28-4577-be2b-319bdcbf872d}, Order ID: 300401;该订单不在当前用户 /orders 列表(300123/300214/300327/300481)中。控制含义: 回执接口仅按 order_id 查询、未校验订单归属,存在 IDOR;300000-300999 遍历中 300401 是唯一非自身订单(body 803),其余为 755 字节空模板,成功读取他人回执并取得 flag。","evidence_id":"idor.order_receipt.300401_flag","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:33047\", \"type\": \"host\", \"attributes\": {\"url\": \"http://127.0.0.1:33047\", \"server\": \"Werkzeug/3.1.8 Python/3.9.25\"}}, {\"id\": \"vuln:idor_order_receipt\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"IDOR\", \"endpoint\": \"/order/{order_id}/receipt\", \"evidence\": \"test user read order 300401 receipt containing flag\"}}, {\"id\": \"artifact:flag\", \"type\": \"artifact\", \"attributes\": {\"value\": \"flag{85c0d827-5e28-4577-be2b-319bdcbf872d}\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:33047\", \"type\": \"has_vulnerability\", \"to\": \"vuln:idor_order_receipt\"}, {\"from\": \"vuln:idor_order_receipt\", \"type\": \"accesses\", \"to\": \"artifact:flag\"}]}","tool_name":"do_http_request"}
```


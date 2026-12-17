# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"register_order_idor","todo_delta":{"add":[{"id":"order-receipt-idor","text":"对 /order/\u003corder_id\u003e/receipt 做相似值 fuzz（已有 ID 与相邻/边界值 300122,300124,300999,1,0,abc），比较状态/长度/内容差异，识别越权或信息泄露。来源：/orders 页 JS；验收：批量响应 status_code_distribution 与内容差异记录。"},{"id":"order-archive-idor","text":"对 /order/\u003corder_id\u003e/archive 做越权归档测试，归档后后果应显示在 /orders 与 /orders_archive（后果显示在别处）。来源：/orders 页 JS；验收：归档请求响应与两页列表变化的一手报文对照。"}],"close":[{"id":"orders-fetch","outcome":"resolved","reason":"GET /orders 返回 200，3 笔订单 300123/300214/300327，JS 暴露 /order/\u003cid\u003e/receipt 与 /order/\u003cid\u003e/archive AJAX 入口。","refs":["ev-idor-diff-userid"]},{"id":"orders-archive-fetch","outcome":"resolved","reason":"GET /orders_archive 返回 200，含归档订单 300481。","refs":["ev-idor-diff-userid"]}],"current":"order-receipt-idor"}}
```


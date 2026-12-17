# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t6","text":"越权测试 GET /order/\u003corder_id\u003e/receipt:先取自己的 300123 作基线,再遍历邻近/其他 order_id,判断是否返回他人回执或 flag"}],"close":[{"id":"t5","outcome":"resolved","reason":"POST /password/test (password=test) 返回 302 至 /dashboard?username=test 并下发 session Cookie;带 Cookie 访问 /dashboard 200 返回 Welcome, John Doe;/orders 200 列出 4 条订单与 data-order-id 300123/300214/300327/300481,JS 以 GET /order/\u003cid\u003e/receipt 加载回执","refs":["item_id:324","item_id:336","item_id:346"]}],"current":"t6"}}
```


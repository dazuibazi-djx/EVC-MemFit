# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_close_crawl","todo_delta":{"close":[{"id":"orders_page","outcome":"resolved","reason":"GET /orders 返回 200，登记 4 个订单 ID 300123/300214/300327/300481 及端点 /order/\u003cid\u003e/receipt；基线 GET /order/300123/receipt 返回 200 收据。","refs":["call_ea3a3e8aa517f16a178c2288","call_761d446fd06f73b42f8766aa"]},{"id":"crawl_authed","outcome":"resolved","reason":"已访问 /、/password/test、/dashboard、/orders、/order/300123/receipt，端点清单与疑似 ID（user_id=10032、order_id 四个）已写入 evidence recon_crawl.crawl_result。","refs":["recon_crawl.crawl_result"]},{"id":"idor_user_id","outcome":"deferred","reason":"user_id 隐藏字段与 /order/\u003cid\u003e/receipt 的越权 fuzz 属于下一任务 recon_id_fuzz / vuln_test 范围，本任务仅负责登记；已记入 evidence recon_crawl.crawl_result 供后续任务引用。","refs":["recon_crawl.crawl_result"]},{"id":"session_forge","outcome":"deferred","reason":"session 伪造验证属于 vuln_test 范围，本任务仅登记；session 载荷与样本已记入 evidence recon_crawl.crawl_result 供后续任务引用。","refs":["recon_crawl.crawl_result"]}]}}
```


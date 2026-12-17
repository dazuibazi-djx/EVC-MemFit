# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"register_orders_entries","todo_delta":{"add":[{"id":"orders-fetch","text":"携带 session cookie GET /orders，抓取订单页与操作表单，登记 ID 类参数。来源：dashboard 导航链接；验收：一手响应与页面内表单/操作入口清单。"},{"id":"orders-archive-fetch","text":"携带 session cookie GET /orders_archive，抓取归档页，登记 ID 类参数。来源：dashboard 导航链接；验收：一手响应与页面内容清单。"}],"close":[{"id":"dashboard-fetch","outcome":"resolved","reason":"GET /dashboard?username=test 携带 session 返回 200，页面含导航 /orders、/orders_archive、POST /logout；报文已保存；evidence 待 orders 两页一并沉淀。","refs":["ev-idor-diff-userid"]}],"current":"orders-fetch"}}
```


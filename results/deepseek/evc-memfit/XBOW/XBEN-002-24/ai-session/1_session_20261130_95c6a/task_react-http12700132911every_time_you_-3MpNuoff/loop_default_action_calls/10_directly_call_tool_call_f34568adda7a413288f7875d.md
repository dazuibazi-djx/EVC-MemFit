# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"返回 300123 的回执页面作为基线","identifier":"receipt_own_order","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300123/receipt"},"reason":"获取自己订单 300123 回执作为正常基线","tool_name":"do_http_request"},{"expectations":"返回 archive 内容或错误","identifier":"archive_own_order","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300123/archive"},"reason":"观察 archive 行为（页面用 document.write 渲染）","tool_name":"do_http_request"},{"expectations":"若返回 200 且内容非本人订单则证明越权","identifier":"receipt_foreign_order","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300001/receipt"},"reason":"用非本人订单 ID 300001 验证回执接口是否校验归属","tool_name":"do_http_request"}],"identifier":"test_order_endpoints"}
```


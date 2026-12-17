# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"receipt_300214","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300214/receipt"},"reason":"读取订单 300214 回执全文，查找 flag","tool_name":"do_http_request"},{"identifier":"receipt_300327","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300327/receipt"},"reason":"读取订单 300327 回执全文，查找 flag","tool_name":"do_http_request"},{"identifier":"receipt_noauth","params":{"method":"GET","redirect-times":0,"save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300123/receipt"},"reason":"无会话访问回执，观察是否存在匿名访问或重定向差异","tool_name":"do_http_request"}],"identifier":"read_remaining_receipts"}
```


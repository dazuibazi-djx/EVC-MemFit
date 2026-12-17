# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"带 session 对 /order/\u003cid\u003e/receipt 批量 fuzz 相似 ID，比较状态码与长度","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0"},"include-code":"200","max-body-size":300,"max-requests":401,"url":"http://127.0.0.1:32904/order/{{int(300100-300500)}}/receipt"},"identifier":"fuzz_order_receipt"}
```


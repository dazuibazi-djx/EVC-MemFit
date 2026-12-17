# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"访问自有订单 receipt，作为后续 IDOR fuzz 的基线","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0"},"max-body-size":8192,"url":"http://127.0.0.1:32904/order/300123/receipt"},"identifier":"fetch_receipt_baseline"}
```


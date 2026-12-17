# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探 Order ID 300124 收据完成遍历验证。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with empty receipt data","directly_call_identifier":"fetch_order_receipt_neighbor","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/order/300124/receipt"},"human_readable_thought":"探 Order ID 300124 收据完成遍历验证。","identifier":"probe_receipt_neighbor_300124","next_movements":[],"server_name":""}
```


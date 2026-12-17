# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"扫描 300160-300660 找出所有存在的订单回执","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"exclude-size":"755","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek"},"identifier":"scan_orders_300_600","max-body-size":100,"max-requests":500,"timeout":10,"url":"http://127.0.0.1:32909/order/{{int(300160-300660)}}/receipt"},"identifier":"scan_order_ids_300_660"}
```


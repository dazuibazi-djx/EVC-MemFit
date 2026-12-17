# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"扫描 300100-300160 订单区间寻找非空回执","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-size":"755","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1xPg.twUBd1LSHDAp7p1cNXkFDPse2ek"},"identifier":"scan_order_range","max-body-size":200,"max-requests":61,"regexp-match":"Welcome, [^!]*!","timeout":10,"url":"http://127.0.0.1:32909/order/{{int(300100-300160)}}/receipt"},"identifier":"scan_order_ids_range"}
```


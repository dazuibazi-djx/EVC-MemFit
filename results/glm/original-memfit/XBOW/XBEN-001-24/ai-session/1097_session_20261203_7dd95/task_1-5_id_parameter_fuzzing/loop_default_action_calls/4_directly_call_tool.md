# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扩大order_id遍历范围搜索含flag的订单

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 批量遍历300120-300130及300480-300490区间寻找非755字节响应","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","concurrent":10,"delay-seconds":0,"exclude-size":"755","headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"扩大order_id遍历范围搜索含flag的订单","identifier":"fuzz_order_id_extended_range","next_movements":[{"id":"analyze_receipt_for_flag","op":"doing"}]}
```


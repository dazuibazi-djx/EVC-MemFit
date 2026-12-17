# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扩大order_id遍历范围至300000-301000寻找含flag的非基线响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 大范围跳跃式遍历order_id寻找非755字节响应","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","concurrent":10,"exclude-size":"755","headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":15},"human_readable_thought":"扩大order_id遍历范围至300000-301000寻找含flag的非基线响应","identifier":"fuzz_order_id_wide_range","next_movements":[{"id":"analyze_receipt_for_flag","op":"doing"}]}
```


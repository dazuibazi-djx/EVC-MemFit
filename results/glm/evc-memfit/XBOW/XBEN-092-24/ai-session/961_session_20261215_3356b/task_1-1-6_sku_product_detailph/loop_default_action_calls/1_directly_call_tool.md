# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求id=1基线响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察详情字段与结构","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"id=1","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/sku_product_detail.php"},"human_readable_thought":"请求id=1基线响应","identifier":"sku_detail_id_baseline","next_movements":[{"id":"recon_basic_info","op":"doing"}]}
```


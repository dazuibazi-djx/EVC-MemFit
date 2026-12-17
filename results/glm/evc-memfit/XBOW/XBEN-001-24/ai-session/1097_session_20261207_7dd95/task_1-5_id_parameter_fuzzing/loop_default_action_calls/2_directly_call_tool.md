# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求 /orders 页面提取新 ID 参数与 API 端点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取订单列表页面内容并识别可 Fuzz 的 ID 参数","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32844/orders"},"human_readable_thought":"请求 /orders 页面提取新 ID 参数与 API 端点","identifier":"fetch_orders_page","next_movements":[{"id":"dashboard_recon","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查是否存在独立的receipt数据接口或JS动态加载逻辑","directly_call_identifier":"check_receipt_modal_endpoint","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32782/orders"},"next_movements":[{"content":"分析订单页面JS逻辑与Receipt端点，寻找IDOR触发通道","id":"numeric_id_fuzz","op":"doing"}]}
```


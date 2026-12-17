# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发现隐藏订单300401(803B)，立即获取完整响应体

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 803字节大于755基线说明有实际内容，检查是否含flag","directly_call_identifier":"fetch_order_300401_receipt","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apLxnw.vDyLuNI9ux--r6yfBGzvWY7bO9o","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32771/order/300401/receipt"},"human_readable_thought":"发现隐藏订单300401(803B)，立即获取完整响应体","next_movements":[{"id":"orderid_batch_300k","op":"doing"}]}
```


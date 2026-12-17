# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 篡改JWT中user_id为10031/10033并访问/orders与/order/300481/receipt验证IDOR

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查不同user_id下订单列表与receipt内容差异","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32782","concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"篡改JWT中user_id为10031/10033并访问/orders与/order/300481/receipt验证IDOR","identifier":"fuzz_jwt_user_id_idor","next_movements":[{"id":"fuzz_jwt_user_id","op":"doing"}]}
```


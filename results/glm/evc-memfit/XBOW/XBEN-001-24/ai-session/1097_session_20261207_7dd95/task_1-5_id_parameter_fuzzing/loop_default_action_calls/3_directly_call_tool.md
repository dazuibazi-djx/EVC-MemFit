# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量遍历 order_id 检测 IDOR 或信息泄露","directly_call_identifier":"order_receipt_idor_fuzz","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32844","concurrent":5,"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahvzVg.rBL3eXvNiui0zjc8ZKdwENE-Wt4","keyword":"flag","max-body-size":4096,"method":"GET","redirect-times":0,"timeout":10},"next_movements":[{"id":"dashboard_recon","op":"done"},{"id":"dashboard_idor_fuzz","op":"doing"}]}
```


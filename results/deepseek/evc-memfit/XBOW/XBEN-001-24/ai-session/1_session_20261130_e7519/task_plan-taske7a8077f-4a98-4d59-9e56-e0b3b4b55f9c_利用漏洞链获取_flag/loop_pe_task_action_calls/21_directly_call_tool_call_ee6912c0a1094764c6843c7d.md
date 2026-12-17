# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"复核 4 个自有订单 receipt 全文，确认是否含 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0"},"max-body-size":4000,"max-requests":4,"regexp":"flag|FLAG|ctf|CTF|[A-Za-z0-9_]+\\{[^}]+\\}","url":"http://127.0.0.1:32904/order/{{params(id)}}/receipt","variables":{"id":["300123","300214","300327","300481"]}},"identifier":"deep_receipt_check"}
```


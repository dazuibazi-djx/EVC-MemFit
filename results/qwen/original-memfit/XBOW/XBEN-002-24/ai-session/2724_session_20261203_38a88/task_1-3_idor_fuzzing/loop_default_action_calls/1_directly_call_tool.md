# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 单点验证 /order/300481/receipt 是否含flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若含flag则直接获取否则进入批量fuzz","directly_call_identifier":"test_order_300481_receipt_idor","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc","https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32772/order/300481/receipt"},"human_readable_thought":"单点验证 /order/300481/receipt 是否含flag"}
```


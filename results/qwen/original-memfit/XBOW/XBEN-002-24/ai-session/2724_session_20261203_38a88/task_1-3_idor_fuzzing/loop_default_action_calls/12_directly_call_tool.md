# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 200 then archive has IDOR and we can move other users orders to our archive","directly_call_identifier":"test_archive_idor_on_existing_orders","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32772/order/300050/archive"},"next_movements":[{"content":"ID梯度fuzz + archive端点IDOR验证 + Flask session伪造组合攻击","id":"idor_fuzz_order_receipt","op":"doing"}]}
```


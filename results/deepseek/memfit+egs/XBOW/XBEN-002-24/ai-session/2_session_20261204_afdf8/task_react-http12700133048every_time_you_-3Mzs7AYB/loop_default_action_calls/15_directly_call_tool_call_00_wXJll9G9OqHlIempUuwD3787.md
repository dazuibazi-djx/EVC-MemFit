# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 300000-300060 订单号，用 archive 的 404/200 差异判断订单是否存在","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"max-requests":61,"timeout":10,"url":"http://127.0.0.1:33048/order/{{int(300000-300060)}}/archive"},"identifier":"enum_archive_300000_300060"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举 300061-300500 订单号，仅显示非 404 响应以定位他人订单","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"max-body-size":300,"max-requests":440,"timeout":10,"url":"http://127.0.0.1:33048/order/{{int(300061-300500)}}/archive"},"identifier":"enum_archive_300061_300500"}
```


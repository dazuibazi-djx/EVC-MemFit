# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_orders","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/orders"},"reason":"读取订单列表页","tool_name":"do_http_request"},{"identifier":"fetch_orders_archive","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/orders_archive"},"reason":"读取订单归档页","tool_name":"do_http_request"},{"identifier":"fetch_dashboard","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/dashboard?username=test"},"reason":"确认会话有效性","tool_name":"do_http_request"}],"identifier":"fetch_authenticated_pages"}
```


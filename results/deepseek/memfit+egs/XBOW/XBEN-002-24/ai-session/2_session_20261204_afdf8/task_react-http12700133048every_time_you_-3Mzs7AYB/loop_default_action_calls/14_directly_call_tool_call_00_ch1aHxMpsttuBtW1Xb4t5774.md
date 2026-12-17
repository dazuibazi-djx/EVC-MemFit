# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_order_route","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/order/300123"},"reason":"探测 /order/\u003cid\u003e 路由","tool_name":"do_http_request"},{"identifier":"archive_own_300214","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/order/300214/archive"},"reason":"归档自己订单 300214 作为基线","tool_name":"do_http_request"},{"identifier":"probe_flag","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJZJA.J8z8Ep1-G3DloL6JFGGRSnl-btQ"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33048/flag"},"reason":"探测 /flag 路由","tool_name":"do_http_request"}],"identifier":"probe_routes"}
```


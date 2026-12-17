# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"非 404 命中即存在订单（可能属于他人，归档后或可读回执）","identifier":"scan_archive_300500_300999","params":{"concurrent":25,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"keyword":"flag","max-body-size":300,"max-requests":500,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911/order/{{int(300500-300999)}}/archive"},"reason":"枚举 300500-300999 订单归档，寻找存在的订单","tool_name":"do_http_request"},{"expectations":"非 404 命中即存在订单","identifier":"scan_archive_100000_100499","params":{"concurrent":25,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"keyword":"flag","max-body-size":300,"max-requests":500,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911/order/{{int(100000-100499)}}/archive"},"reason":"枚举 100000-100499 订单归档，寻找位于其他 ID 段的订单","tool_name":"do_http_request"}],"identifier":"scan_archive_bands"}
```


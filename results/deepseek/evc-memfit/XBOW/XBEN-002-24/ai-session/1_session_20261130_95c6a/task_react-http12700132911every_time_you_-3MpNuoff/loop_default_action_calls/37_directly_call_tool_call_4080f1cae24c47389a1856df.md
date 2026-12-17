# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"确认 300214 是否仍属于 test 的活跃订单","identifier":"orders_test_recheck","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"max-body-size":3000,"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders"},"reason":"复查 test 当前订单列表状态","tool_name":"do_http_request"},{"expectations":"重点看 1/100/1000/12345/99999/1000000 等是否存在（200）","identifier":"probe_small_order_ids_archive","params":{"concurrent":10,"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"max-body-size":400,"max-requests":30,"method":"GET","timeout":10,"url":"http://127.0.0.1:32911/order/{{params(i)}}/archive","variables":{"i":["1","2","3","10","100","101","1000","1001","1111","1234","12345","1337","2024","9999","10000","10001","123456","99999","100000","200000","400000","500000","600000","700000","800000","900000","999999","1000000","3000000","9999999"]}},"reason":"用归档接口（存在性 oracle）探测常见/特殊订单 ID","tool_name":"do_http_request"}],"identifier":"check_order_state_and_probe_ids"}
```


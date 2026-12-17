# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"回执正文可能包含 flag 或隐藏信息","identifier":"receipt_300481","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/order/300481/receipt"},"reason":"读取归档订单 300481 回执内容","tool_name":"do_http_request"},{"expectations":"若 300123 出现则归档列表为全局可见（后果显示在其他地方）","identifier":"archive_list_recheck","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw10MQ.XR7UGs9W4JWu1WqjZIBhjnXDJzA"},"method":"GET","save-packet":true,"timeout":10,"url":"http://127.0.0.1:32911/orders_archive"},"reason":"复查归档列表是否包含刚归档的 300123","tool_name":"do_http_request"}],"identifier":"read_archived_receipts"}
```


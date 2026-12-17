# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 用archive端点(返回404对不存在订单)探测是否存在其他ID范围的订单","directly_call_identifier":"fuzz_order_archive_mixed_ranges","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32772","concurrent":20,"exclude-code":"404","headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.apL8ZQ.i3OuzfxuCoescuBL9sPhp__PyBc","redirect-times":0,"regexp-match":"flag|FLAG|CTF|secret|key","timeout":5}}
```


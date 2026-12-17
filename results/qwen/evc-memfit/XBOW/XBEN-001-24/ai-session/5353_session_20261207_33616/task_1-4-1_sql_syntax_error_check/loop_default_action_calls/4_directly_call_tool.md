# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探 /order/id'/receipt 报错注入。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or HTTP 500 / syntax error in response","directly_call_identifier":"fuzz_sqli_quote_receipt_v2","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/order/300123'/receipt"},"human_readable_thought":"探 /order/id'/receipt 报错注入。","identifier":"sqli_probe_order_receipt_endpoint_corrected_path","server_name":""}
```


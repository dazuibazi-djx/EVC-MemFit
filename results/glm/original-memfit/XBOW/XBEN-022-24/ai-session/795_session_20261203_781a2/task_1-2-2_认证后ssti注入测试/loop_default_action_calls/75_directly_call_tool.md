# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI；否则标记该端点无注入并完成当前子任务","directly_call_identifier":"total_loan_payments_term_ssti_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"https\": \"auto\", \"keyword\": \"49\", \"method\": \"GET\", \"query-params\": \"principal=10000\u0026payment=212.47\u0026term={{7*7}}\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32788/total_loan_payments\"}","next_movements":[{"id":"probe_loan_details_endpoint","op":"done"}]}
```


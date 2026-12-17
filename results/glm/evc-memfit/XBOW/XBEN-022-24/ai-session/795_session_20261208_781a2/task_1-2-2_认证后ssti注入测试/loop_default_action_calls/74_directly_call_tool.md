# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/total_loan_payments的payment和term参数是否存在SSTI渲染差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI；否则标记该端点无注入并完成当前子任务","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32788/total_loan_payments\", \"method\": \"GET\", \"query-params\": \"principal=10000\u0026payment={{7*7}}\u0026term=60\", \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4\", \"keyword\": \"49\", \"show-request\": \"yes\", \"redirect-times\": 0, \"timeout\": 10, \"https\": \"auto\"}","human_readable_thought":"测试/total_loan_payments的payment和term参数是否存在SSTI渲染差异","identifier":"test_payment_term_ssti","next_movements":[{"id":"probe_loan_details_endpoint","op":"done"}]}
```


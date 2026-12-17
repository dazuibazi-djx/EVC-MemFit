# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, verify /order/{id}/receipt and archive responses contain business data under authenticated context","directly_call_identifier":"probing_receipt_archive_endpoints","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"https":"auto","max-body-size":8192,"redirect-times":3,"timeout":10},"identifier":"auth_probe_exposed_order_api_ids","next_movements":[{"content":"正在对发现的业务订单ID(300123/300481等)执行基于Receipt和Archive接口的递增Fuzzing测试","id":"fuzz_order_id","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证32815上/amortization端点是否存在SSTI

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response returned; check if /amortization exists or 404","directly_call_identifier":"test_ssti_amortization_32815","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"User-Agent: Mozilla/5.0","method":"GET","query-params":"term={{7*7}}","timeout":10,"url":"http://127.0.0.1:32815/amortization"},"human_readable_thought":"验证32815上/amortization端点是否存在SSTI"}
```


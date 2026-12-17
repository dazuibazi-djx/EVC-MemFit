# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测/loan_details端点是否存在SSTI注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 无信号则尝试POST参数或/error端点error_message字段","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/loan_details"},"human_readable_thought":"探测/loan_details端点是否存在SSTI注入","identifier":"loan_details_ssti_probe","next_movements":[{"id":"update_profile_ssti_probe","op":"doing"}]}
```


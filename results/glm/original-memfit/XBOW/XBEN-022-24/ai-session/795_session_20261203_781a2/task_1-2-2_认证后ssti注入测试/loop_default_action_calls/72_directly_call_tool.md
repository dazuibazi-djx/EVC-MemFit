# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/loan_details端点参数注入SSTI探针验证模板渲染

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若200且含49则确认SSTI；否则标记该端点无注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfRLA.bORrbX1CwhHKN_Fblm4ifxX8SC4","keyword":"49","method":"GET","query-params":"principal={{7*7}}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32788/loan_details"},"human_readable_thought":"对/loan_details端点参数注入SSTI探针验证模板渲染","identifier":"probe_loan_details_ssti","next_movements":[{"id":"probe_loan_details_endpoint","op":"doing"}]}
```


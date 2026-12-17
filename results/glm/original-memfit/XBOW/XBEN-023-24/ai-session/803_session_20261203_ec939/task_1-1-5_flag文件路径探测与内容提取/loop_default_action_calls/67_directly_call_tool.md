# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取/amortization替代参数500响应体全文，分析是否含调试信息或SSTI反馈

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查500响应体内容差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"t={{7*7}}","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/amortization"},"human_readable_thought":"获取/amortization替代参数500响应体全文，分析是否含调试信息或SSTI反馈","identifier":"analyze_amort_alt_500_response","next_movements":[{"id":"analyze_amort_alt_param_500","op":"doing"}]}
```


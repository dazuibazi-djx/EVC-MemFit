# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 测试/amortization端点替代参数是否可作为SSTI注入点并提取flag","directly_call_identifier":"test_amortization_ssti_via_alt_params","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"analyze_amort_alt_param_500","op":"done"},{"content":"利用/amortization替代参数(t/te等)的500反馈通道验证SSTI渲染并提取flag","id":"exploit_amortization_alt_param_ssti","op":"add"}]}
```


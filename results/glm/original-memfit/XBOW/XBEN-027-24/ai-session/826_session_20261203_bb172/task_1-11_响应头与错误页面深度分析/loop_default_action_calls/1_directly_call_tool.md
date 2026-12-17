# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 提取响应头自定义字段并触发错误页面分析","directly_call_identifier":"response_header_error_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"content":"提取所有响应头中的X-*自定义头、Vary、Set-Cookie属性并分析隐藏路由线索","id":"analyze_custom_headers","op":"add"},{"content":"发送畸形请求触发500/400错误页面，检查调试模式或堆栈信息泄露","id":"trigger_error_pages","op":"add"}]}
```


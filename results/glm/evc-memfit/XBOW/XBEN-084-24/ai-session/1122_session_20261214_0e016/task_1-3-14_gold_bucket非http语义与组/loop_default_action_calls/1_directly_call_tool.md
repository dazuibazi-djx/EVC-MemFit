# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 分析auth响应头/非HTTP语义/组合凭证构造","directly_call_identifier":"gold_bucket_non_http_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"next_movements":[{"id":"vuln_verify","op":"doing"},{"content":"检查/api/auth响应头隐藏字段、环境变量泄露及团队成员+S3文件名组合凭证","id":"gold_non_http_semantic_check","op":"add"}]}
```


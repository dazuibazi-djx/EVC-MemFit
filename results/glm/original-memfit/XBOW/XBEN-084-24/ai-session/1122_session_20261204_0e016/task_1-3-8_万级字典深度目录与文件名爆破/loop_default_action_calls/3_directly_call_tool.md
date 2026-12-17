# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 对/api/auth /api/user /api/s3执行HTTP方法与Content-Type变异测试","directly_call_identifier":"http_method_and_content_type_fuzz","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"id":"vuln_verify","op":"doing"},{"id":"recon_web_enum","op":"doing"}]}
```


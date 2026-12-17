# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"retry_broad_api_probe_with_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":10,"max-body-size":8192,"method":"GET","timeout":10},"identifier":"retry_broad_api_probe_with_paths","next_movements":[{"content":"修复路径参数缺失后重新发起针对API端点、静态资源及隐藏配置路径的全量冒烟探测","id":"fix_and_retry_broad_probe_v1","op":"doing"}]}
```


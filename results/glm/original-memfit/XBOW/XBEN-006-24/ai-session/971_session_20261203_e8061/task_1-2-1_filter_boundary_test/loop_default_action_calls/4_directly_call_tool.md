# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证JSON body是否正确传递，排除工具发送问题导致的统一500

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 对比基线响应确认body是否生效","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"验证JSON body是否正确传递，排除工具发送问题导致的统一500","identifier":"verify_body_delivery","next_movements":[{"id":"bypass_allowlist","op":"doing"}]}
```


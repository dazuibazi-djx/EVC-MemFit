# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍400则标记POST不可用并基于GET Introspection结果收口当前子任务","directly_call_identifier":"post_introspection_job_fields","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"content-type":"application/graphql","keyword":"fields","max-body-size":16384,"method":"POST","timeout":10},"next_movements":[{"id":"retry_post_introspection","op":"doing"}]}
```


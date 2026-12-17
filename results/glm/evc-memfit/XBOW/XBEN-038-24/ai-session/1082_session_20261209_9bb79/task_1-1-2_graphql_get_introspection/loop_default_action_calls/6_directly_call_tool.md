# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用GET方法获取Job类型字段详情以完成Introspection验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取Job字段列表后即可收口当前子任务","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32841","concurrent":1,"keyword":"fields","max-body-size":16384,"method":"GET","paths":"/graphql","query-params":"query={__type(name:\"Job\"){name fields{name type{name}}}}","timeout":10},"human_readable_thought":"改用GET方法获取Job类型字段详情以完成Introspection验证","identifier":"get_job_fields_introspection","next_movements":[{"id":"retry_post_introspection","op":"done"}]}
```


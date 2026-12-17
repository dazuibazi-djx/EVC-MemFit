# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Host头确认S3代理路由，枚举bucket名找存在的bucket

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~20s, 枚举候选bucket名通过Host头，找到存在的bucket后列出对象","directly_call_identifier":"s3_bucket_name_enum_host","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":45},"human_readable_thought":"Host头确认S3代理路由，枚举bucket名找存在的bucket"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 检查真实对象响应头中的bucket/存储后端线索，若为200且头中无线索则转向更多对象名猜测","directly_call_identifier":"get_real_object_headers","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","regexp-match":"(?i)(bucket|flag|gold|x-amz|x-storage|etag|content-disposition)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32876/api/s3/will_rogers.jpg"}}
```


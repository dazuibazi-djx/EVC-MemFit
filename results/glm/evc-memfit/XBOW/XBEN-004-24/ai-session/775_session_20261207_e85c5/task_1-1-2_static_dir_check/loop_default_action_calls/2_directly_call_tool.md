# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量检查静态资源目录与文件响应类型及内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 22 targets batch check via single request tool fallback","directly_call_identifier":"batch_static_resource_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32785/static/"},"human_readable_thought":"批量检查静态资源目录与文件响应类型及内容","identifier":"static_dir_check_1","next_movements":[{"content":"批量检查12个静态目录与10个文件的响应类型及内容","id":"static_dir_file_check","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取 /static/ 目录响应完成双端点分析

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to finish if timeout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32838/static/"},"human_readable_thought":"获取 /static/ 目录响应完成双端点分析","identifier":"fetch_static_dir_response","next_movements":[{"id":"root_static_analysis","op":"done"}]}
```


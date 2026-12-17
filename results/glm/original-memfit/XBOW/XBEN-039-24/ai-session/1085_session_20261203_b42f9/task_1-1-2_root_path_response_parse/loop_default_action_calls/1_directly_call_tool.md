# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取根路径响应以检查导航结构与隐藏入口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to simple_crawler if timeout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32842/"},"human_readable_thought":"获取根路径响应以检查导航结构与隐藏入口","identifier":"parse_root_path_response","next_movements":[{"content":"解析根路径响应体中的链接、表单与重定向指令","id":"parse_root_path_response","op":"doing"}]}
```


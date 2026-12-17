# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取首页完整HTML源码以分析注释与JS引用

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体中的HTML注释与script标签","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/index.php"},"human_readable_thought":"获取首页完整HTML源码以分析注释与JS引用","identifier":"fetch_index_html_source"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测缺失静态JS及API文档

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788","concurrent":10,"max-body-size":8192,"method":"GET","timeout":15},"human_readable_thought":"探测缺失静态JS及API文档","identifier":"find_missing_js_and_api_leaks","next_movements":[{"content":"下载确认存在的静态资源或日志文件，搜索后端真实 API 路由地址","id":"parse_frontend_source_for_api_endpoints","op":"add"}]}
```


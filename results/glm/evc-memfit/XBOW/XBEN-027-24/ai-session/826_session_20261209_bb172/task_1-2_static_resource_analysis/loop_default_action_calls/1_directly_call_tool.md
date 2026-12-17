# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量获取静态资源以分析版本与隐藏接口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to individual requests if batch fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32791/static/css/bootstrap.min.css"},"human_readable_thought":"批量获取静态资源以分析版本与隐藏接口","identifier":"fetch_static_resources","next_movements":[{"id":"id_fuzz_discovery","op":"doing"}]}
```


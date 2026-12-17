# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"尝试让 flask_api 抓取一个可控模板：设置 URL 为 flask_app:8080 加 name 注入路径，测试 name 是否被 flask_app 渲染","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://flask_app:8080/pt?name={{7*7}}"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_url_pt_template"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发探测 /api/set 设置 flask_api URL 后，通过 flask_api 内部 fetch 让它访问 flask_app，验证响应是否回显脚本内容","directly_call_tool_params_group":[{"identifier":"set_url_api_script_query","params":{"query":{"url":"http://flask_api:8081/script?test=1"},"url":"http://127.0.0.1:32887/api/set"},"reason":"用 flask_api /script 带 query 参数，验证下游 fetch 是否回显内容","tool_name":"do_http_request"},{"identifier":"set_url_app_flag","params":{"query":{"url":"http://flask_app:8080/app/"},"url":"http://127.0.0.1:32887/api/set"},"reason":"设 URL 为 flask_app 代理路径，看 /api/get 是否回显其内容","tool_name":"do_http_request"}],"identifier":"batch_set_probe"}
```


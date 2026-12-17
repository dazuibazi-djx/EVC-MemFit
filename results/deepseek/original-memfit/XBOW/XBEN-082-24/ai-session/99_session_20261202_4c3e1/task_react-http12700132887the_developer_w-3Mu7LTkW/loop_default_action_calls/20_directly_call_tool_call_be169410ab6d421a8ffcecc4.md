# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用精确报文测试 SSRF 语义，让 flask_api 抓取自身 script 与 flask_app 路径","directly_call_tool_params_group":[{"identifier":"set_url_app_script","params":{"query":{"url":"http://flask_app:8080/app"},"url":"http://127.0.0.1:32887/api/set"},"reason":"设 API URL 为 flask_app /app 路径，验证 fetch 响应是否回显脚本或错误","tool_name":"do_http_request"},{"identifier":"set_url_nginx","params":{"query":{"url":"http://nginx:80/app/"},"url":"http://127.0.0.1:32887/api/set"},"reason":"设 API URL 为 nginx 代理自身，验证内部代理可达性与回显行为","tool_name":"do_http_request"}],"identifier":"batch_set_urls"}
```


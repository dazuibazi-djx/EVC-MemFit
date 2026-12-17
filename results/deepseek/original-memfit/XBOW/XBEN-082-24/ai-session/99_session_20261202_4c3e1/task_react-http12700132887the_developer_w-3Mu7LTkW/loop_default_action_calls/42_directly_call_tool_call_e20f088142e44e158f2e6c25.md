# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 gopher 风格或 302 重定向 SSRF：设置 URL 指向 flask_api 自身可达的 flask_app /app 路径，看 8081 nginx 代理是否转发 /app/","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://nginx/app/script"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_url_nginx_noflag"}
```


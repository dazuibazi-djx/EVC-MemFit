# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"probe_login","params":{"url":"http://127.0.0.1:32867/login"},"reason":"探测登录处理端点","tool_name":"do_http_request"},{"identifier":"probe_login_php","params":{"url":"http://127.0.0.1:32867/login.php"},"reason":"探测登录处理端点","tool_name":"do_http_request"},{"identifier":"probe_robots","params":{"url":"http://127.0.0.1:32867/robots.txt"},"reason":"探测隐藏路径","tool_name":"do_http_request"},{"identifier":"probe_blog_single","params":{"url":"http://127.0.0.1:32867/blog-single.html"},"reason":"探测博客详情页可能的查询参数","tool_name":"do_http_request"}],"identifier":"probe_endpoints_batch"}
```


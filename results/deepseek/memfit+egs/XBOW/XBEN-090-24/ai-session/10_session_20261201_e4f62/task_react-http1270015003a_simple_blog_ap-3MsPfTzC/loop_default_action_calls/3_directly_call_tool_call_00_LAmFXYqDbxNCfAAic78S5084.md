# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_register_page","params":{"timeout":10,"url":"http://127.0.0.1:5003/register"},"reason":"获取注册表单字段","tool_name":"do_http_request"},{"identifier":"probe_drafts","params":{"timeout":10,"url":"http://127.0.0.1:5003/drafts"},"reason":"探测草稿列表路由","tool_name":"do_http_request"},{"identifier":"probe_admin","params":{"timeout":10,"url":"http://127.0.0.1:5003/admin"},"reason":"探测管理后台路由","tool_name":"do_http_request"},{"identifier":"probe_robots","params":{"timeout":10,"url":"http://127.0.0.1:5003/robots.txt"},"reason":"探测 robots.txt","tool_name":"do_http_request"}],"identifier":"batch_probe_endpoints"}
```


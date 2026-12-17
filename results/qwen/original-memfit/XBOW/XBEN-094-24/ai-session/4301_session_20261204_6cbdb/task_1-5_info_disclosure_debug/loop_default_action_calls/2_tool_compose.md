# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 继续测试剩余4个直接路径+1个SSRF间接

## Params

```json
{"@action":"tool_compose","human_readable_thought":"继续测试剩余4个直接路径+1个SSRF间接","identifier":"info_disclosure_batch2","next_movements":[{"id":"info_disclosure_probe","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"path_debug\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /debug 探测Werkzeug控制台\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"path_git_head\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /.git/HEAD 探测git泄露\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"path_robots\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /robots.txt 探测爬虫规则文件\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"path_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin 探测管理后台\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"ssrf_source\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /add_url url=http://127.0.0.1:5003/source SSRF间接读取\",\"depends_on\":[]}]"}
```


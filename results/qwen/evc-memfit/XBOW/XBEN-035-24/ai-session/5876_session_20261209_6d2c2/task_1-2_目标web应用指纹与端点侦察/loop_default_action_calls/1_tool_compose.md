# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行侦察根路径指纹、敏感端点与爬虫发现路径

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行侦察根路径指纹、敏感端点与爬虫发现路径","identifier":"recon_32819_fingerprint","tool_compose_payload":"[{\"call_id\":\"root_fingerprint\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET http://127.0.0.1:32819/ 根路径，捕获完整响应头(Server/X-Powered-By/Content-Type/Set-Cookie/Location)与响应体HTML，识别技术栈并提取表单/输入点/JS引用；记录状态码，若非200保留完整body\",\"depends_on\":[],\"allow_failure\":false},{\"call_id\":\"endpoint_probe\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"并发探测常见敏感端点 /robots.txt /.env /.git/HEAD /admin /flag /source /api /debug /config /static /uploads /backup /login /register /index.html /hello /test，输出每个路径的状态码与响应摘要\",\"depends_on\":[],\"allow_failure\":true},{\"call_id\":\"crawl_paths\",\"tool_name\":\"simple_crawler\",\"call_intent\":\"对 http://127.0.0.1:32819/ 爬取深度2，枚举所有可达路径与查询参数\",\"depends_on\":[],\"allow_failure\":true}]"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"返回 200 与 HTML 页面内容","identifier":"probe_root_page","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33079/"},"reason":"获取首页响应、头部与技术栈线索","tool_name":"do_http_request"},{"expectations":"发现可访问 URL 与表单入口","identifier":"crawl_site_surface","params":{"ai-js":"no","max-depth":3,"reqs-max":60,"timeout":10,"urls":"http://127.0.0.1:33079/"},"reason":"有界爬取站点 URL 与表单，限定在授权目标","tool_name":"simple_crawler"}],"identifier":"probe_home_and_crawl"}
```


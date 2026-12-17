# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"获得首页内容、登录表单与功能链接","identifier":"fetch_homepage","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:5003/"},"reason":"获取首页 HTML，确认应用结构与登录入口","tool_name":"do_http_request"},{"expectations":"发现 URL、表单、端点列表","identifier":"crawl_site","params":{"max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:5003/"},"reason":"有界爬取发现站点可见 URL、参数与 API 端点","tool_name":"simple_crawler"}],"identifier":"recon_homepage_crawl"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_root_page","params":{"timeout":10,"url":"http://127.0.0.1:32973/"},"reason":"获取目标首页与响应头, 建立基线","tool_name":"do_http_request"},{"identifier":"crawl_target_surface","params":{"max-depth":3,"reqs-max":60,"timeout":10,"urls":"http://127.0.0.1:32973/"},"reason":"有界爬取站点可见 URL 与表单入口","tool_name":"simple_crawler"}],"identifier":"fetch_root_and_crawl"}
```


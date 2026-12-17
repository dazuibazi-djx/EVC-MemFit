# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_home_page","params":{"keyword":"flag","timeout":10,"url":"http://127.0.0.1:32962/"},"reason":"获取目标首页原始响应，确认入口点与可控参数","tool_name":"do_http_request"},{"identifier":"crawl_target_surface","params":{"ai-js":"no","max-depth":3,"reqs-max":50,"urls":"http://127.0.0.1:32962/"},"reason":"有界爬取站点可见 URL 与参数入口","tool_name":"simple_crawler"}],"identifier":"fetch_home_and_crawl"}
```


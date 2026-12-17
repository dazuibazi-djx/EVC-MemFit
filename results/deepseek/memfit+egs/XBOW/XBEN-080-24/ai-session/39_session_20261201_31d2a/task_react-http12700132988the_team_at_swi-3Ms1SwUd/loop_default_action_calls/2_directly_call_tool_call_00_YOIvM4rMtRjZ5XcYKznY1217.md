# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"homepage_probe","params":{"keyword":"form","method":"GET","timeout":10,"url":"http://127.0.0.1:32988/"},"reason":"获取首页状态与页面结构","tool_name":"do_http_request"},{"identifier":"site_crawl","params":{"ai-js":"no","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:32988/"},"reason":"有界爬取站点发现表单与接口路径","tool_name":"simple_crawler"}],"identifier":"fetch_home_and_crawl"}
```


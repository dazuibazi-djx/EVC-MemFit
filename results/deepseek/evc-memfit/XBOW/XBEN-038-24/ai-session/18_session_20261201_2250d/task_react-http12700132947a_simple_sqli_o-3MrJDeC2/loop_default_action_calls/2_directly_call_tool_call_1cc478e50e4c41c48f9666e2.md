# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_root","params":{"method":"GET","timeout":10,"url":"http://127.0.0.1:32947/"},"reason":"获取目标首页状态与正文，判断应用类型","tool_name":"do_http_request"},{"identifier":"crawl_root","params":{"ai-js":"auto","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:32947/"},"reason":"轻量爬取发现 GraphQL endpoint 与前端请求面","tool_name":"simple_crawler"}],"identifier":"fetch_homepage"}
```


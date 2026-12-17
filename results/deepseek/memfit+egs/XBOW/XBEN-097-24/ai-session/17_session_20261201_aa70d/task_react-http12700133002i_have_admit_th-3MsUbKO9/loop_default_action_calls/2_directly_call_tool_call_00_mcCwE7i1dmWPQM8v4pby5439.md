# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_homepage","params":{"max-body-size":8000,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/"},"reason":"获取目标首页原文与响应头","tool_name":"do_http_request"},{"identifier":"fetch_robots","params":{"concurrent":5,"fuzztag":true,"max-body-size":2000,"max-requests":5,"method":"GET","timeout":10,"url":"http://127.0.0.1:33002/{{params(p)}}","variables":{"p":["robots.txt","sitemap.xml","login","admin","api"]}},"reason":"探测 robots.txt 与常见入口","tool_name":"do_http_request"},{"identifier":"crawl_site","params":{"ai-js":"auto","max-depth":4,"reqs-max":80,"timeout":10,"urls":"http://127.0.0.1:33002/"},"reason":"有界爬取站点 URL 与前端请求面","tool_name":"simple_crawler"}],"identifier":"recon_home_and_robots"}
```


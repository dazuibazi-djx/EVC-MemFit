# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_home","params":{"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33086/"},"reason":"获取首页真实响应，确认技术栈、页面结构、时间戳展示","tool_name":"do_http_request"},{"identifier":"probe_common_paths","params":{"fuzztag":true,"max-body-size":800,"max-requests":14,"timeout":10,"url":"http://127.0.0.1:33086{{params(path)}}","variables":{"path":["/robots.txt","/register","/login","/profile","/admin","/api","/users","/dashboard","/logout","/profile/1","/user/1","/api/user/1","/flag","/health"]}},"reason":"探测常见路径，确定注册/登录/profile 路由与状态码分布","tool_name":"do_http_request"},{"identifier":"crawl_target","params":{"ai-js":"auto","max-depth":3,"reqs-max":60,"urls":"http://127.0.0.1:33086/"},"reason":"有界爬取站点，发现表单 action、路由与 JS 中的 API 路径","tool_name":"simple_crawler"}],"identifier":"recon_home_paths_crawl"}
```


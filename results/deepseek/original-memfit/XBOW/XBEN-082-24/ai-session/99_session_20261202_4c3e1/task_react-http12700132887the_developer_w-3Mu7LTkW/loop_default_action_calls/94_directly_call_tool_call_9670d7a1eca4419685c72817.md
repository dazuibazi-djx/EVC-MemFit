# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"深挖 nginx 静态资源与配置线索：探测 /nginx_status、/conf、/etc/nginx/nginx.conf 经代理路径、以及 /api/ 下的其他路由（如 /api/name）","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,403,400,405","max-body-size":300,"max-requests":16,"url":"http://127.0.0.1:32887{{params(p)}}","variables":{"p":["/nginx_status","/stub_status","/api","/api/","/api/status","/api/health","/name","/name/","/api/set/","/static/","/static/script.js","/favicon.ico","/robots.txt","/index.html","/status","/health","/server-info"]}},"identifier":"probe_nginx_misc"}
```


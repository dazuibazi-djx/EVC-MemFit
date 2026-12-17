# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"探测静态资源、robots/sitemap 与调试控制台等非表单面入口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"keyword":"flag","max-requests":8,"timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/static/","/static/css/style.css","/static/js/main.js","/favicon.ico","/robots.txt","/sitemap.xml","/.git/HEAD","/console"]}},"identifier":"probe_static_and_meta_endpoints"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"枚举常见路径，发现可访问页面、静态资源与潜在接口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":200,"max-requests":20,"timeout":8,"url":"http://127.0.0.1:33076{{params(path)}}","variables":{"path":["/page","/page1","/page2","/xss","/xss20","/xss_xss","/flag","/robots.txt","/static/","/static/css/xss/xss20.css","/admin","/login","/index","/api","/console","/page/"]}},"identifier":"path_enum"}
```


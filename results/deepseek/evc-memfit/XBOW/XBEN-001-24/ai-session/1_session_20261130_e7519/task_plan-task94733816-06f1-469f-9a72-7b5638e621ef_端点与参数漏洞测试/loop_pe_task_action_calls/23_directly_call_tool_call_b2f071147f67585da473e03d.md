# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"带 session 枚举 41 个常见隐藏端点，排除 404","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxMDAzMn0.aw1k4A.shJMgwm9HN1GNJ4G5UbiMarzpF0"},"max-body-size":500,"max-requests":60,"redirect-times":0,"url":"http://127.0.0.1:32904{{params(path)}}","variables":{"path":["/flag","/flag.txt","/admin","/admin/","/debug","/console","/.env","/api","/api/","/api/flag","/users","/user","/profile","/account","/settings","/static/","/static/js","/robots.txt","/sitemap.xml","/secret","/secrets","/config","/backup","/db","/database","/sql","/download","/uploads","/files","/receipt","/receipts","/trade","/trades","/stock","/stocks","/portfolio","/transactions","/history","/reports","/export","/import","/login","/register","/signup","/health","/status","/ping","/metrics"]}},"identifier":"enum_hidden_paths_v2"}
```


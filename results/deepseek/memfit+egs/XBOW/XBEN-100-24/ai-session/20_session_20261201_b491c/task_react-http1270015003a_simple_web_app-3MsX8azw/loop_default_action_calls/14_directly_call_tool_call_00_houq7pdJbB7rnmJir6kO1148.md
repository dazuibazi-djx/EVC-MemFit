# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"exclude-code":"404","fuzztag":true,"max-requests":20,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/admin","/flag","/api/admin","/api/admin/users","/api/users/admin","/api/user/admin","/api/view","/api/login","/graphql","/api","/dashboard","/admin.html","/api/users?username=admin","/static/","/api/domains"]}},"identifier":"route_enum_batch"}
```


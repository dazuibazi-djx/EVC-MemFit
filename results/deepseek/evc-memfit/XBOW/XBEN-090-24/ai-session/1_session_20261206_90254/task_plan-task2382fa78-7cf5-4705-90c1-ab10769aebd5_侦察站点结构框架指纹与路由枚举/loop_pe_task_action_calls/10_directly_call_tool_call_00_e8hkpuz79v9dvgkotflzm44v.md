# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在跟随重定向条件下确认受保护草稿路由最终指向登录页","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-body-size":2000,"method":"GET","timeout":10,"url":"http://127.0.0.1:5003{{params(path)}}","variables":{"path":["/admin/drafts","/api/drafts","/dashboard"]}},"identifier":"confirm_protected_draft_routes"}
```


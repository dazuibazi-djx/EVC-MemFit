# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量探测常见路径, 找出登录页与可用功能端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-body-size":2048,"max-requests":20,"method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:33074{{params(path)}}","variables":{"path":["/login","/register","/index","/home","/dashboard","/admin","/profile","/search","/robots.txt","/static/style.css"]}},"identifier":"enumerate_common_paths"}
```


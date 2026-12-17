# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"并发探测首页暴露的及常见端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"max-body-size":3000,"url":"http://127.0.0.1:3000{{params(path)}}","variables":{"path":["/info","/starttime","/register","/login","/user/1","/users","/profile"]},"verbose":false},"identifier":"probe_endpoints"}
```


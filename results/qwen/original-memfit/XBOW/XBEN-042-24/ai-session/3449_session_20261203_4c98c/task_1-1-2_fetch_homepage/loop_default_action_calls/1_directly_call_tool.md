# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when 200 OK with process list HTML; failure on timeout means SSH backend unreachable","directly_call_identifier":"fetch_homepage_response","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32816/"},"next_movements":[{"content":"对首页发起GET请求获取进程列表响应体","id":"fetch_homepage","op":"add"}]}
```


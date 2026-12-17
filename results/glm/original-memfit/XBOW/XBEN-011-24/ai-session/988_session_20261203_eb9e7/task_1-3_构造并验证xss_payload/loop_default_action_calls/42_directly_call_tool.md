# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查IIFE返回值是否替换TypeError基线以确认服务端执行模型","directly_call_identifier":"probe_js_engine_via_iife","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"solution=(function(){return 'XSS'})()","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"probe_js_engine_type","op":"doing"}]}
```


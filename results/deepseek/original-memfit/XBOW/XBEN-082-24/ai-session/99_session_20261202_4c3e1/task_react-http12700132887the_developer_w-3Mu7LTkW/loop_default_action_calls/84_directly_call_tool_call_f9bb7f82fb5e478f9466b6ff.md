# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取 api/get 触发 flask_api fetch 宿主 8899 服务，检查日志是否收到来自容器的请求","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"sleep 2; cat /tmp/fetch_log.txt","timeout":10},"identifier":"check_fetch_log"}
```


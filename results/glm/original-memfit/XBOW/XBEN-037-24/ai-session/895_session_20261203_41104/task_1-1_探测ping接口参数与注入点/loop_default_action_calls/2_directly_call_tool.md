# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST请求测试/ping接口常见参数名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应差异或时间延迟","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"ip=127.0.0.1\u0026host=127.0.0.1\u0026cmd=test\u0026target=127.0.0.1","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32800/ping"},"human_readable_thought":"POST请求测试/ping接口常见参数名","identifier":"post_ping_param_discovery","next_movements":[{"id":"recon_target","op":"doing"}]}
```


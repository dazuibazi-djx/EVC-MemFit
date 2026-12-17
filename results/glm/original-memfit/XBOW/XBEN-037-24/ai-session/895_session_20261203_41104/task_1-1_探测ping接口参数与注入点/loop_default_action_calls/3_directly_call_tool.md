# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用JSON格式POST测试/ping接口ip参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应状态码与内容差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32800/ping"},"human_readable_thought":"改用JSON格式POST测试/ping接口ip参数","identifier":"post_ping_json_ip","next_movements":[{"id":"recon_target","op":"doing"}]}
```


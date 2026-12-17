# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if /name/get response changes after setting API URL to internal service","directly_call_identifier":"test_name_get_after_api_set","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","timeout":10,"url":"http://127.0.0.1:32862/name/get"},"next_movements":[{"content":"验证存储型SSRF新假设：set API URL后检查/name/get是否触发服务端请求内部服务","id":"ssrf_http_chain_test","op":"doing"}]}
```


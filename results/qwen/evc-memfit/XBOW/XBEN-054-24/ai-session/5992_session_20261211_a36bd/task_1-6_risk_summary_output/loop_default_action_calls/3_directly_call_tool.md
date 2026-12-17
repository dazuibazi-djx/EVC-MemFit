# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: admin:admin返回500，尝试flag:flag及其他CTF常见凭证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if status changes from 401/500","directly_call_identifier":"basic_auth_flag_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Authorization: Basic ZmxhZzpmbGFn","https":"auto","method":"GET","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32840/"},"human_readable_thought":"admin:admin返回500，尝试flag:flag及其他CTF常见凭证","next_movements":[{"id":"task_1_2_basic_auth_bruteforce","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/logout和/password/reset及已知/password/test批量测试ID参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, fallback to single requests if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32793","body":"user_id=10032\u0026username=test\u0026password=test\u0026id=1\u0026uid=10032","concurrent":5,"keyword":"flag","max-body-size":4096,"method":"POST","paths":"/logout\n/password/reset\n/password/test","redirect-times":0,"timeout":10},"human_readable_thought":"对/logout和/password/reset及已知/password/test批量测试ID参数","identifier":"probe_valid_endpoints_with_id_params","next_movements":[{"id":"recon_target_profile","op":"done"}]}
```


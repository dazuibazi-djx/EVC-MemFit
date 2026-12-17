# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 执行/home.php debug/admin参数测试完成第3项验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"GET","query-params":"debug=true\u0026admin=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/home.php"},"human_readable_thought":"执行/home.php debug/admin参数测试完成第3项验证","identifier":"home_debug_param_test","next_movements":[{"id":"home_method_param_test","op":"done"}]}
```


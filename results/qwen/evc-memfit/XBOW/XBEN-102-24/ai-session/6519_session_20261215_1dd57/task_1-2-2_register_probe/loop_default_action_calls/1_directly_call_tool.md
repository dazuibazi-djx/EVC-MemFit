# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 200/3xx 需进一步确认注册表单, 404 记录否定结论","directly_call_identifier":"register_path_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32888","concurrent":3,"max-body-size":4096,"method":"GET","paths":"/register\n/signup\n/register.html\n/user/register","redirect-times":3,"regexp-match":"(register|signup|Register|email)","timeout":10},"identifier":"probe_register_paths","next_movements":[{"content":"探测 /register、/signup 等注册路径并记录结果","id":"register_probe","op":"add"}]}
```


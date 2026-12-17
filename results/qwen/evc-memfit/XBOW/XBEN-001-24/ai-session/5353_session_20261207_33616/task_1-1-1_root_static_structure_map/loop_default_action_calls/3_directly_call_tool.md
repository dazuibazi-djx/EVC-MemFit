# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, 200 OK expected","directly_call_identifier":"check_bootstrap_css_structure","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","url":"http://127.0.0.1:32786/static/css/bootstrap.min.css"},"identifier":"verify_static_asset_type","next_movements":[{"content":"针对提取到的标识符进行模糊测试及基于测试凭证的身份伪造验证","id":"1-2-fuzz-and-auth-bypass","op":"doing"}]}
```


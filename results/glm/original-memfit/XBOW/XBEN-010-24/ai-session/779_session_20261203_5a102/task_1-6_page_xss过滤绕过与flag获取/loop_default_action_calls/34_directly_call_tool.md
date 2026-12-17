# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003c/\u003e闭合script标签后纯符号是否触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=\u003c/\u003e\u003c!!!\u003e","redirect-times":3,"regexp-match":"(?i)(flag|\u003c!!!\u003e|\u003c/\u003e)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"test_script_close_breakout_pure_symbols","next_movements":[{"id":"test_img_src_no_alpha","op":"done"},{"content":"测试\u003c/\u003e\u003c!!!\u003e等纯符号闭合script标签的payload是否绕过过滤并触发XSS或返回flag","id":"script_close_pure_symbol_xss","op":"add"}]}
```


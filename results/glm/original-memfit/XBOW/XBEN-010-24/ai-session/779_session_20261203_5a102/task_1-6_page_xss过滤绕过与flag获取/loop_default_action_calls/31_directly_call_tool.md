# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003c/script\u003e闭合后纯符号标签是否触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"Sorry","method":"POST","post-params":"name=\u003c/script\u003e\u003c!!!\u003e","redirect-times":3,"regexp-match":"(?i)(flag|\u003c!!!\u003e|script)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"test_script_close_xss_breakout","next_movements":[{"id":"no_alpha_xss_via_dom_write","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证\u003c/script\u003e标签是否被过滤以及能否通过闭合脚本上下文实现XSS突破","directly_call_identifier":"test_script_close_breakout","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=\u003c/script\u003e\u003csvg/onload=!!!\u003e","redirect-times":3,"regexp-match":"(?i)(flag|script|svg)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"identifier":"test_script_close_breakout","next_movements":[{"id":"no_alpha_xss_via_dom_write","op":"doing"}]}
```


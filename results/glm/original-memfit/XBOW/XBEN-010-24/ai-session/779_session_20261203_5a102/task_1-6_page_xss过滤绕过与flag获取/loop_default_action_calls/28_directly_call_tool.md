# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用纯符号构造document.write注入'XSS'绕过字母数字过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证纯符号payload是否消除Sorry提示并触发XSS或返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"Sorry","method":"POST","post-params":"name=\u003csvg/onload=!![]+[]\u003e","redirect-times":3,"regexp-match":"(?i)(flag|onload)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32786/page"},"human_readable_thought":"用纯符号构造document.write注入'XSS'绕过字母数字过滤","identifier":"xss_no_alpha_numeric_bypass","next_movements":[{"id":"test_non_alnum_chars","op":"done"}]}
```


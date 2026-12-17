# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查逗号运算符是否使setter赋值成功并返回flag","directly_call_identifier":"test_comma_operator_setter_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution=(alert('XSS'),'XSS')","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/page"},"next_movements":[{"id":"transform_to_js_syntax_space","op":"doing"}]}
```


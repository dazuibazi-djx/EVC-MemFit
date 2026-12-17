# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证Twig模板表达式是否被解析","directly_call_identifier":"ssti_basic_expression_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"name={{7*7}}","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/"},"next_movements":[{"content":"验证Twig SSTI漏洞并尝试获取flag","id":"ssti_verify","op":"add"}]}
```


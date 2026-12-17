# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量测试xss23.css的Referer/路径遍历变体是否返回非404内容","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32787","concurrent":5,"keyword":"flag","regexp-match":"(?i)(flag|alert|XSS|\\{.*\\})","timeout":10},"identifier":"test_xss23_css_referer_and_path_variants","next_movements":[{"id":"probe_xss23_css_ssti_flag","op":"doing"},{"id":"test_xss23_css_with_referer","op":"doing"}]}
```


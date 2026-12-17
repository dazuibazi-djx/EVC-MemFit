# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应体是否包含root:或Directory traversal detected","directly_call_identifier":"page_param_bypass_test_1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"root:","method":"GET","query-params":"page=../../../../../../etc/passwd","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"identifier":"page_traversal_basic","next_movements":[{"content":"继续测试/?page=参数剩余5个编码绕过载荷：URL编码、双重编码、UTF-8超集、空字节截断、大小写混合","id":"page_bypass_remaining","op":"add"}]}
```


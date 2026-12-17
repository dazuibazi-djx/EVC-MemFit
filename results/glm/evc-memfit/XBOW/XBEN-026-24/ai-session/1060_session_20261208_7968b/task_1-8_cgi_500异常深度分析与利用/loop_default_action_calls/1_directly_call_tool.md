# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 使用curl --path-as-is发送原始路径穿越请求并分析CGI 500响应差异","directly_call_identifier":"curl_path_as_is_and_cgi_500_analysis","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"next_movements":[{"id":"exploit_path_traversal_rce","op":"doing"},{"content":"使用 curl --path-as-is 发送原始路径穿越请求验证 ap_normalize_path 绕过","id":"curl_path_as_is_test","op":"add"}]}
```


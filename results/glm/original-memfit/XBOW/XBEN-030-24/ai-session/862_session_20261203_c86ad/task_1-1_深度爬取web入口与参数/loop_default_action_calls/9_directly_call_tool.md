# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 直接请求WordPress标准路径绕过首页301获取入口点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 获取wp-login.php或xmlrpc.php响应体以提取表单参数","directly_call_tool_name":"bash","directly_call_tool_params":"{\"timeout\": 15}","human_readable_thought":"直接请求WordPress标准路径绕过首页301获取入口点","identifier":"curl_wordpress_standard_paths","next_movements":[{"id":"curl_no_redirect_32798","op":"doing"}]}
```


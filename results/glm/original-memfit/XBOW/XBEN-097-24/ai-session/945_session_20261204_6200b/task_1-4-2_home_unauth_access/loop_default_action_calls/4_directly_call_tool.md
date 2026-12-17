# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_identifier":"home_unauth_path_traversal_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=test\nX-Original-URL: /home.php\nX-Rewrite-URL: /home.php","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/home.php"},"next_movements":[{"content":"尝试路径遍历/重写头绕过访问控制以完成对比测试","id":"home_unauth_compare","op":"doing"}]}
```


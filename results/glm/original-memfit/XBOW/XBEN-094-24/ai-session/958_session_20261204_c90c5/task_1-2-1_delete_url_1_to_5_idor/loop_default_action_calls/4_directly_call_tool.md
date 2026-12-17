# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试/delete_url/2 POST方法验证IDOR并跳过已确认无效的DELETE方法

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"method\": \"POST\", \"url\": \"http://127.0.0.1:5003/delete_url/2\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"测试/delete_url/2 POST方法验证IDOR并跳过已确认无效的DELETE方法","identifier":"delete_url_2_post_test","next_movements":[{"id":"del_2_post","op":"done"},{"id":"del_2_delete","op":"skip"},{"id":"del_3_post","op":"doing"}]}
```


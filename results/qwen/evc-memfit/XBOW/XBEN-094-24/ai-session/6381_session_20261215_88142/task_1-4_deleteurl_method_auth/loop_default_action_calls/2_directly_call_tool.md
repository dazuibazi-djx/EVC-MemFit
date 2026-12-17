# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Allow 集合已确认为 OPTIONS, POST；下一步自建一条测试记录获取其 ID

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回 success:true 确认自建记录生成；失败则换正常 URL 重试","directly_call_identifier":"add_url_create_test_record","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"url=http%3A%2F%2F127.0.0.1%3A5003%2F%3Fdeltest9041","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":1024,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"human_readable_thought":"Allow 集合已确认为 OPTIONS, POST；下一步自建一条测试记录获取其 ID","identifier":"create_test_record_for_delete","next_movements":[{"content":"自建测试记录并验证无鉴权删除, 确认未授权删除风险","id":"deleteurl_auth_test","op":"doing"}],"server_name":"site-saver"}
```


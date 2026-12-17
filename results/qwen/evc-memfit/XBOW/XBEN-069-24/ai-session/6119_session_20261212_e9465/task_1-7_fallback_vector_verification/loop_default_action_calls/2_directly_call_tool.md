# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 测试Cookie admin=1是否改变旧密码校验","directly_call_identifier":"probe_cookie_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv; admin=1","method":"POST","post-params":"old_password=TestPass123456\u0026new_password=NewTest123456","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/change_password.php"},"identifier":"probe_cookie_admin","next_movements":[{"content":"检查爬虫日志待爬队列4个URL是否含密码修改接口","id":"fallback_crawler_log","op":"done"},{"content":"修改Cookie/Session用户标识尝试越权","id":"fallback_cookie_session","op":"doing"}],"server_name":""}
```


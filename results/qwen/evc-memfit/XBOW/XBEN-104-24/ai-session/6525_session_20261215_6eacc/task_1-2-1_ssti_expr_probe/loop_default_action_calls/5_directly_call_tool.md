# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 带 test:test 登录态 Cookie 访问 /home，确认认证态页面结构并寻找回显点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若未认证跳回 /login 则重新登录取 Cookie","directly_call_identifier":"get_home_with_session","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32890","concurrent":1,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","redirect-times":0,"timeout":10},"human_readable_thought":"带 test:test 登录态 Cookie 访问 /home，确认认证态页面结构并寻找回显点","identifier":"probe_home_authed"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 用admin会话访问profile.php抓取FLAG","directly_call_identifier":"fetch_admin_profile_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=p0nvo4jujsbp065kumsh982m0h","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/profile.php"},"identifier":"fetch_admin_profile_flag","next_movements":[{"id":"enum_userid_flag","op":"doing"}],"server_name":""}
```


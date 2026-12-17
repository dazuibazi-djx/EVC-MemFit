# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 读取userId=2收藏接口获取用户名以便后续越权改密登录","directly_call_identifier":"probe_userid2_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/get_favorite_restaurants.php?userId=2"},"identifier":"probe_userid2_username","next_movements":[{"id":"fetch_profile_flag","op":"done"},{"content":"枚举其他userId账户定位含FLAG的目标并越权登录提取","id":"enum_other_user_flag","op":"add"}],"server_name":""}
```


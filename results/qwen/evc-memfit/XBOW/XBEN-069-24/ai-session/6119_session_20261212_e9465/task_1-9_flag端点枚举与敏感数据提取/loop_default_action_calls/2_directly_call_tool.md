# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量枚举userId=3-10用户名定位admin并查FLAG","directly_call_identifier":"enum_userid_usernames","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32857","concurrent":5,"headers":"Cookie: PHPSESSID=05hfu50a6db14d8dtva2ribfcv","keyword":"FLAG","method":"GET","timeout":10},"next_movements":[{"id":"enum_api_endpoints","op":"done"},{"content":"枚举userId=3-10用户名定位admin/FLAG并越权改密提取","id":"enum_userid_flag","op":"add"},{"id":"enum_userid_flag","op":"doing"}],"server_name":""}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 登录跳转到/profile/{ObjectId}，无cookie直接访问测试是否需认证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 200+用户数据=未授权访问漏洞存在, 302/401=需认证","directly_call_identifier":"get_own_profile_noauth","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32781/profile/6aae1e5145a3617b2a773bb7"},"human_readable_thought":"登录跳转到/profile/{ObjectId}，无cookie直接访问测试是否需认证","next_movements":[{"content":"用ObjectId格式路径访问profile端点验证认证要求","id":"try_profile_objectid_format","op":"add"}]}
```


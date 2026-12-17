# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 落档/adminpanel风险，随后逐条上报其余风险","directly_call_identifier":"file_adminpanel_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"URL path","payload":"/adminpanel","severity":"middle","summary":"对根路径的目录字典爆破发现未在任何页面链接中引用的隐藏目录 /adminpanel（HTTP 200 登录页）。该管理入口对未授权用户完全可达，虽 /adminpanel/profile 有中间件 307 保护，但登录入口本身暴露扩大了攻击面（可针对性爆破凭据/探测认证接口 /api/auth、/api/user）。","target":"http://127.0.0.1:32876/","title":"隐藏管理后台 /adminpanel 目录暴露 / Hidden Admin Panel Directory Exposure","type":"info-exposure"},"next_movements":[{"id":"file_known_risks","op":"doing"}],"server_name":"cybersecurity-risk_adminpanel"}
```


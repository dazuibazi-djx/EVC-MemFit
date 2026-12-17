# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 记录成功后写否定结论文件","directly_call_identifier":"risk_username_enum_leak","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"POST /register 提交 username=admin 返回 200 并包含 Username already exists 提示；与不存在用户名的注册成功响应（302）形成明显差异，构成用户名枚举侧信道。同一测试中确认 admin 为真实存在的注册用户。","parameter":"username","payload":"username=admin\u0026password=x\u0026confirm_password=x\u0026submit=注册","severity":"low","summary":"注册接口对已存在用户名返回差异化提示 Username already exists，攻击者可批量枚举有效用户名（已确认 admin 为真实注册用户）。结合本站草稿路径 /{username}/drafts 以用户名为标识符，该泄露可辅助定位越权目标账号。","target":"http://127.0.0.1:5003/register","title":"注册接口用户名枚举侧信道 / Username Enumeration via Registration","type":"info-exposure"},"next_movements":[{"id":"risk_username_enum_leak","op":"doing"}]}
```


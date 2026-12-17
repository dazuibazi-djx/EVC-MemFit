# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, record admin profile hidden flag information disclosure","directly_call_identifier":"risk_info_leak_flag_in_profile","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"userId (via IDOR to admin session)","payload":"flag{faba79b5-8a02-43ad-aea8-e28cf8fd9024}","severity":"middle","summary":"当以 admin（userId=7）身份登录后访问 /profile.php，响应 HTML 中包含一个隐藏 div 元素 \u003cdiv id=\"ctf-flag\"\u003e，明文暴露 CTF flag 字符串。该字段仅对 admin 用户可见，普通用户 profile 页面无此元素，属于敏感信息通过客户端渲染泄露。结合 IDOR 写入漏洞可被低权限用户间接获取。","target":"http://127.0.0.1:32855/profile.php","title":"管理员 Profile 页面隐藏 Flag 信息泄露 / Hidden CTF Flag in Admin Profile Page","type":"info-exposure"},"next_movements":[{"content":"上报admin profile隐藏flag信息泄露漏洞","id":"info_leak_risk_record","op":"doing"}]}
```


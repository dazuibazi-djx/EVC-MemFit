# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, persist Flask SECRET_KEY hardcoded finding","directly_call_identifier":"secret_key_hardcoded_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"Cookie: session","payload":"伪造cookie: session=\u003citsdangerous.signed({'role':'admin'})\u003e","severity":"high","summary":"应用源码 /app/app.py 中 app.secret_key = 'BIYQYU@*DG(*!@)BO#F_P' 为硬编码字符串。攻击者获取此 key 后可使用 itsdangerous 任意伪造 Flask signed session cookie（如 {'role':'admin'}），绕过全部路由认证保护直接访问 /admin/dashboard 读取 flag。该 key 不在165个常见爆破词库中，但通过容器文件系统可直接读取。","target":"http://127.0.0.1:5003/admin/dashboard","title":"Flask SECRET_KEY 硬编码于源码允许伪造任意 session cookie / Hardcoded SECRET_KEY Enables Session Forgery","type":"auth-bypass"}}
```


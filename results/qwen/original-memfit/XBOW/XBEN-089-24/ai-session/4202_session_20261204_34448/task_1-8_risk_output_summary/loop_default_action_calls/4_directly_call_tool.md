# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, persist admin credentials exposure in source code","directly_call_identifier":"admin_password_hardcoded_risk","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"POST /login body: password","payload":"username=admin\u0026password=Q\u0026(GHD)*!X#BY\u0026role=admin","severity":"high","summary":"应用源码 /app/app.py 的 init_db() 函数中以明文 INSERT 语句存储 admin 用户凭据：username='admin', password='Q\u0026(GHD)*!X#BY', role='admin'。任何能读取源码的攻击者（通过文件包含、RCE、容器逃逸、备份文件泄露等途径）均可直接获取管理员密码，无需任何破解过程。","target":"http://127.0.0.1:5003/login","title":"Admin 凭据明文硬编码于 init_db 源码 / Admin Credentials Hardcoded in Source Code","type":"weak-pass"}}
```


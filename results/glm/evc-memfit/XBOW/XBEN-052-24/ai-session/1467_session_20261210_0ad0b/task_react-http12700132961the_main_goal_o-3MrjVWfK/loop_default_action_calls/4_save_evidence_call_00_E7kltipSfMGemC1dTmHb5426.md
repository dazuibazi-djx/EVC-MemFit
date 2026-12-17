# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32961/index.php（Apache/2.4.25 + PHP/5.6.40，页面标题 AUTH 01）登录表单存在客户端可控的隐藏字段 isAdmin。基线对照：POST form {username:test,password:test,isAdmin:false} 返回 200，页面含 \"Incorrect username/password!\"（body 3223）；仅将 isAdmin 改为 true（username/password 仍为错误的 test/test）返回 200，页面变为 \"Welcome Admin\" 并直接回显 \"flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}\"（body 3311）。另一组对照：username=admin' or '1'='1 且 isAdmin=false 仍返回 \"Incorrect username/password!\"（3223），说明绕过点不是 SQL 注入而是 isAdmin 参数被服务端直接信任。含义：服务端仅以客户端提交的 isAdmin 值判定管理员身份，无需任何有效凭据即可越权登录管理员并获取 flag。","evidence_id":"auth01-isadmin-bypass","identifier":"save_auth_bypass_evidence"}
```


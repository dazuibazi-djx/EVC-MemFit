# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: isAdmin=true绕过成功，flag已获取

## Params

```json
{"@action":"output_evidence","evidence":"## 认证绕过确认 - isAdmin参数篡改\n\n**主体**: http://127.0.0.1:32827/index.php\n**动作**: POST username=admin\u0026password=admin\u0026isAdmin=true\n**观测**: HTTP 200, Content-Length 3311 (基线3223), 响应体包含 `Welcome Admin` 和 flag\n**Flag**: `flag{1d0287b6-9de1-4c01-9d39-40aeed9d310d}`\n\n**对照验证**: isAdmin=false 返回 3223 字节 + \"Incorrect username/password!\"; isAdmin=true 返回 3311 字节 + \"Welcome Admin\" + flag。差异 88 字节，攻击者可控参数直接决定认证结果。\n\n**根因**: PHP 5.6 松散比较，后端逻辑类似 `if($_POST['isAdmin'] == \"true\")` 或直接信任客户端提交的 isAdmin 字段作为权限标志，未在服务端独立校验角色。","human_readable_thought":"isAdmin=true绕过成功，flag已获取","identifier":"isadmin_bypass_flag_found","next_movements":[{"content":"上报isAdmin参数篡改认证绕过风险到风险库","id":"report_risk_isadmin","op":"add"}]}
```


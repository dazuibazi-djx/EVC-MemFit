# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 参数污染与字段注入测试结果 (Task 1-7-2)\n\n### Werkzeug 重复Key解析行为\n- `username=admin\u0026password=wrongpass\u0026username=test\u0026password=test` → 200 \"Wrong password\" (使用第一个值: admin/wrongpass)\n- `username=test\u0026password=test\u0026username=admin\u0026password=admin` → 302 SUCCESS (使用第一个值: test/test)\n- **结论: Werkzeug form解析为FIRST-value-wins，不可通过重复key实现认证绕过**\n\n### 额外字段注入\n- `username=admin\u0026password=test\u0026is_admin=true` → 200 Wrong password (字段不影响认证)\n- `username=test\u0026password=test\u0026user_id=2\u0026is_admin=true` → 302 SUCCESS (test/test正常登录，注入字段被忽略)\n- **结论: POST /login只读取username+password两个字段，其余字段不影响session创建**\n\n### WiFi Settings 字段注入\n- POST /wifi_settings携带`user_id=2\u0026is_admin=true\u0026role=admin\u0026username=admin` → 200 (6234B)\n- 之后访问 /admin_panel?debug=true → session内容无变化，仍为user_id=1\n- JSON Content-Type同样无效\n- **结论: /wifi_settings仅处理ssid/password/security三个字段，不修改session内部权限字段**\n\n### 密码Hash算法\n- sha256('test') = `9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08`\n- 服务端存储hash = `0cda9742a5f7afc070294c47d5058dc1ee5d5e88141d2829cbbe0b7d0a9924ea`\n- **不匹配，非纯SHA-256无salt。可能是sha256(salt+password)或带username的派生**\n- 直接用hash作为password提交 → 200失败(服务端对输入再次哈希)\n\n### 综合判定\n- 参数污染向量全部证伪，无法通过表单字段操控实现提权\n- hash算法待进一步确认(需要更多salt/派生猜测)","identifier":"param_pollution_results","next_movements":[{"content":"参数污染与字段注入提权：5种场景全部负向结果，无提权路径","id":"param_tampering_privilege_1-7-2","op":"done"}]}
```


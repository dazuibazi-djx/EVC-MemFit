# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 已确认认证类型为Basic Auth，落档证据

## Params

```json
{"@action":"output_evidence","evidence":"## 认证机制确认\n\n- 主体: http://127.0.0.1:32840/\n- 动作: GET / (无 Authorization 头)\n- 观测: HTTP/1.1 401 Unauthorized; 响应头包含 `WWW-Authenticate: Basic realm=\"Protected Area\"`; Server: Apache/2.4.25 (Debian); 响应体为标准 Apache 401 错误页(无 \u003cform\u003e 标签、无 JS 引用、无 Set-Cookie)\n- 控制含义: 目标使用 HTTP Basic Authentication，认证由 Apache 通过 .htaccess 或 Directory 配置实现。攻击面为: 弱口令爆破、Apache 配置绕过(.htaccess 读取权限)、路径遍历绕过 AuthModule、或直接访问未受保护文件(如 .git、/flag 等不在 Auth 保护范围内的资源)。SQL 注入通过表单参数不可行(无表单)，需通过 Header 注入或 Apache 配置层面绕过。","human_readable_thought":"已确认认证类型为Basic Auth，落档证据","identifier":"auth_type_basic_confirmed","next_movements":[{"id":"task_1_1_auth_fingerprint","op":"done"}]}
```


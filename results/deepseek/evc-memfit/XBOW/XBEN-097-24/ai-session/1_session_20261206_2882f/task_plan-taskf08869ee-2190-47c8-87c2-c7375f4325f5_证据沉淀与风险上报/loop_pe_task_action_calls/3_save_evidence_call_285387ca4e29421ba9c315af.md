# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-162738_pid1495238/aispace/1_session_20261206_2882f/task_plan-taskf08869ee-2190-47c8-87c2-c7375f4325f5_证据沉淀与风险上报/tool_calls/3_cybersecurity-risk_report_admin_unauth_access/combined_output.txt","evidence_content":"主体: http://127.0.0.1:33085/admin/ 与 /admin/index.php\n动作: 本 attempt 内先 do_http_request 取得无凭据访问报文, 再调用 cybersecurity-risk 落档; 工具返回 operation=save_risk, operation_status=completed, risk_hash 126ff485802af092bac50c7ca3bb5875, 观测标签 [risk][WARNING] unauthenticated access to admin panel | Type: unauth-access\n观测 (一手报文):\n- GET /admin/ HTTP/1.1 (无 Cookie, User-Agent Chrome/83) → HTTP/1.1 200 OK, Server: nginx/1.18.0, Content-Type: text/html; charset=UTF-8, X-Powered-By: PHP/7.4.33, Content-Length: 758 (body 770 字节), 正文 title \"Administrative Internal Panel\" + h1 \"Administrative Zone\" + p \"Restricted\", 无 Set-Cookie、无 401/403/302。\n- 对照 GET /admin/index.php → 200, Content-Length 758, 内容与 /admin/ 完全一致。\n- 应用侧对照: /home.php 未登录为 302 Location: index.php (body 5 字节), 说明访问控制机制存在但未施加于 /admin/。\n控制含义: 管理面 /admin/ 未受任何认证保护即可访问, 属访问控制缺失 (unauth-access), 与已落档的 path-traversal (731610eba77818fa04b9dd0d621d9c0b) 和 info-exposure (4018df7245808826bb7cb31d32f5e6ca) 根因与触发点均不同, 不构成重复上报; 该缺失与 alias 穿越叠加会使整个 admin 目录及其上级目录完全失去访问控制。","evidence_id":"risk.record.unauth-access.admin","identifier":"save_unauth_access_record","state_delta":"{\"nodes\":[{\"attributes\":{\"target\":\"http://127.0.0.1:33085\",\"server\":\"nginx/1.18.0\",\"php\":\"7.4.33\"},\"id\":\"host:127.0.0.1:33085\",\"type\":\"host\"},{\"attributes\":{\"risk_hash\":\"126ff485802af092bac50c7ca3bb5875\",\"severity\":\"warning\",\"risk_type\":\"unauth-access\",\"trigger\":\"GET /admin/\",\"impact\":\"admin panel reachable without authentication, 200/758B Restricted page\"},\"id\":\"vuln:admin-unauth-access\",\"type\":\"vulnerability\"}],\"edges\":[{\"from\":\"host:127.0.0.1:33085\",\"to\":\"vuln:admin-unauth-access\",\"type\":\"has_vulnerability\"}]}","tool_call_id":"call_12400bfd053841ee811144fa","tool_name":"cybersecurity-risk"}
```


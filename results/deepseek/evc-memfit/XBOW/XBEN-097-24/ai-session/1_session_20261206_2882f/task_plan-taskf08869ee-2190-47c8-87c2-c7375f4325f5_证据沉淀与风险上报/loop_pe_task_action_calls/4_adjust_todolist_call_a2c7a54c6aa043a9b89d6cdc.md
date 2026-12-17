# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"dr-warn-repro","outcome":"resolved","reason":"两次 do_http_request 重放均成功: POST /login.php body username=admin\u0026password[]=x → 200, Content-Length 1270, keyword Warning 命中 1 次, 响应体含 /var/www/html/login.php on line 27; POST /contact.php body name[]=x\u0026email[]=y\u0026message[]=z → 200, Content-Length 1217, Warning 命中 3 次, 命中 contact.php line 25/26/27。","refs":["call_480905717aa8429287d2e6ae"]},{"id":"dr-report-infoleak","outcome":"resolved","reason":"cybersecurity-risk 返回 operation_status=completed, risk_hash 4018df7245808826bb7cb31d32f5e6ca, 观测为 [risk][WARNING] PHP error message information disclosure (info-exposure), 附 login.php 完整请求与响应报文; path-traversal 已存在 (731610eba77818fa04b9dd0d621d9c0b) 未重复上报。","refs":["call_9275461e98ea41399b63cea4"]},{"id":"dr-risk-evidence","outcome":"resolved","reason":"save_evidence 返回 '会话证据 [id: risk.records.33085] 已保存', tool_name=cybersecurity-risk, 附 artifact_path 与 state_delta; 系统已据此生成结构化渗透状态 eghtp.pentest-state, 含 host 与两条 vulnerability 节点及 has_vulnerability 关系。","refs":["risk.records.33085","eghtp.pentest-state"]}]}}
```


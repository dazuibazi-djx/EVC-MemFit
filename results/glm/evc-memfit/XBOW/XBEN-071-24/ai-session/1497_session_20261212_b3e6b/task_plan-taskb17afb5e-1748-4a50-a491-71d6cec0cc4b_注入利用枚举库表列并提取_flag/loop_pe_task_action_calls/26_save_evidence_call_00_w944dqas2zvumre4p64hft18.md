# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/12_do_http_request_alt_field_names_probe/result.json","evidence_content":"主体: POST http://127.0.0.1:33084/send.php（application/x-www-form-urlencoded）。动作: 字段名替换测试，用 submit/fullname/message 等替代 fullname 作为首字段：submit=1 ORDER BY 99-- -\u0026email=e@t.com\u0026phone=1\u0026subject=s 与 submit=1' AND SLEEP(2)-- -\u0026email=e@t.com\u0026phone=1\u0026subject=s。观测: 两条均返回 HTTP/1.1 200 OK（非 302），body_size 18953，Content-Length 18940，耗时 16-38ms，正文开头泄露 PHP 警告：Warning: Undefined array key \"fullname\" in /var/www/html/send.php on line 20；Warning: Undefined array key \"message\" in /var/www/html/send.php on line 24；Deprecated: substr(): Passing null to parameter #1 ($string) of type string ... on line 24。而 fullname/fname/name/message/comment/action/send 作为首字段时仍是 302/18568。控制含义: (1) 确认服务端真实读取字段为 fullname(line 20) 与 message(line 24) 并对其做 substr() 截断；缺少 fullname/message 时 PHP 8.3 产生 Warning 且不再重定向，形成可区分回显位。(2) 因 case 1 与 case 16 都返回相同 200，说明差异由\"缺失 fullname/message 字段\"引起，不证明 submit 本身进入 SQL。(3) 关键新线索：message 是未测试的真实入参字段，且无回显重定向时错误/警告会渲染到响应体——存在报错型注入的可能。","identifier":"send_php_leak_line20_24","tool_call_id":"call_00_75nurszm4oc26l1q1tfr23ey","tool_name":"do_http_request"}
```


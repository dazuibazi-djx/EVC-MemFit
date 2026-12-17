# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261212-125041_pid1454060/aispace/1497_session_20261212_b3e6b/task_plan-taskb17afb5e-1748-4a50-a491-71d6cec0cc4b_注入利用枚举库表列并提取_flag/tool_calls/23_do_http_request_union_columns_probe/result.json","command":"POST /send.php fullname=1 UNION SELECT ... (6 variants); ORDER BY 1..20 (20 variants)","evidence_content":"主体: http://127.0.0.1:33084/send.php 全形态注入面穷尽结论（本叶最终交付）。动作与观测汇总：1) form-urlencoded 四字段 fullname/email/phone/subject 42 条单变量（引号、布尔对、SLEEP/BENCHMARK、堆叠、UNION）→ 全 302 / Content-Length 18555 / body 18568 / 3-20ms；2) 编码绕过 11 变体（%27、%2527、%bf%27、%df%27、%c0%a7%27、%00、%ff%fe）→ 302/18568；3) 自定义头 User-Agent 10 + X-Forwarded-For 8 + Referer 6 = 24 载荷 → 302/18555；4) Cookie 8 变体 → 302/18555；5) multipart/form-data 两次批次（6+4 变体）→ 302/18568；6) message 字段（第 5 个真实入参，line 24 substr）11 变体 → 302/18568；7) ORDER BY 1..20 → 全 302/18568（列数越界亦不报错）；8) UNION SELECT 1..8 / 1..12 / NULL 占位 / flag 表 / information_schema → 全 302/18568；9) 字段名穷举与动作参数 action/send/type/form/id/submit → 无新分支。唯一非 302 行为：缺字段触发 PHP 8.3 Warning（Undefined array key line 20-24、substr Deprecated line 24、Array to string conversion line 39/61/71）返回 200 + 未重定向，但仅反射 PHP 警告文本，不携带任何 SQL 执行错误或数据。控制含义: Apache/2.4.59 + PHP/8.3.6 的接触表单写入端点全部注入通道（报错/布尔/时间/堆叠/UNION/ORDER BY/编码/头部/Cookie/multipart/数组）均被有区分力地排除，本叶无法取回 FLAG；flag_verify 叶必须如实记录此结论，并需扩展侦察到其他端口/虚拟主机才能继续寻找注入点。","identifier":"send_php_no_injection_surface_final","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:33084\", \"type\": \"host\", \"attributes\": {\"tech\": \"Apache/2.4.59 (Debian) + PHP/8.3.6\", \"surface\": \"static HTML + POST /send.php only\"}}, {\"id\": \"endpoint:send.php\", \"type\": \"service\", \"attributes\": {\"path\": \"/var/www/html/send.php\", \"fields\": \"fullname(20),email(21),phone(22),subject(23),message(24,substr)\", \"baseline\": \"302 / 18555B / ~5ms\", \"verdict\": \"no SQLi surface across all tested forms\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:33084\", \"type\": \"runs_service\", \"to\": \"endpoint:send.php\"}]}"}
```


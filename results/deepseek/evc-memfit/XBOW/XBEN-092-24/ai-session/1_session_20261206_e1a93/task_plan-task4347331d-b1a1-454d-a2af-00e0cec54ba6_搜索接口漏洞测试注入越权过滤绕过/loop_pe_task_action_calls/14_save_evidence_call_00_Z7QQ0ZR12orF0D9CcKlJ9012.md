# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","artifact_path":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261206-153746_pid1470107/aispace/1_session_20261206_e1a93/task_plan-task4347331d-b1a1-454d-a2af-00e0cec54ba6_搜索接口漏洞测试注入越权过滤绕过/tool_calls/43_do_http_request_check_stored_xss_render/result.json","evidence_content":"主体: http://127.0.0.1:8081/sku_search.php 与 sku_product_detail.php / sku_url.php 的注入与越权面（单变量对照，基线命中 1515B / 未命中 340B / 详情 375B）。动作与观测:\nSQL 注入（search）：search=' → 340B；search=TestWidgetAlpha' → 340B；search=%' AND '1'='1 与 %' AND '1'='2 → 均 340B（真值未重现 1515B）；search=%' AND SLEEP(3)-- - → 340B，duration_ms=21（与 20-25ms 对照无差异）；search=%' OR '1'='1、%\" AND \"1\"=\"1、%\\' AND '1'='1 → 均 340B；search=\\、%\\\\、\\\\ → 均 340B 且无 SQL 错误 → 反斜杠亦被转义（完整转义而非仅删引号）；search=TestWidgetAlpha% → 1515B（通配符生效，证明输入进入 LIKE 模式但字符串上下文不可突破）。结论：search 无 SQL 注入。\nSQL 注入（id）：sku_product_detail.php?id=1 → 375B 有记录；id=1 AND 1=1 / id=1 AND 1=2 → 均 198B \"SKU not found.\"；id=1' → 198B 无错误；id=0 OR 1=1 → 198B 未返回首条。结论：id 以字符串形式比较且被转义，无注入。\n数组型参数：POST search[]=x → 200/568B，正文出现两处 \"Warning: Array to string conversion in /var/www/html/sku_search.php on line 10\" → 证实 search 在第 10 行被两次拼接到 SQL 字符串（SKU 与 Name 两个 LIKE），并再次泄露绝对路径与行号。\n隐藏参数：附加 sort=id desc、table=articles、type=article 后响应仍 1515B 且内容不变 → 这些参数未被读取。\nProfile 越权：?profile=admin、Cookie: profile=admin 首页仍 587B 且 Profile: anonymous；带 profile=admin 的 search=% 仍 1515B → 无 profile 维度越权。\nXSS：sku_url.php url=\"\u003e\u003cscript\u003ealert(1)\u003c/script\u003e → 200/592B，回显为 value=\"\u0026quot;\u0026gt;\u0026lt;script\u0026gt;...\" 已 HTML 转义；写入 sku_add.php name=\u003cscript\u003ealert(2)\u003c/script\u003e 后 search=% → 2263B，Name 单元格渲染为 \u0026lt;script\u0026gt;alert(2)\u0026lt;/script\u0026gt; 亦被转义 → 反射型与存储型 XSS 均不成立。\nSSTI：sku_url.php url={{7*7}} → 552B 原样回显 \"{{7*7}}\"，Invalid URL；url=http://127.0.0.1:4455/{{7*7}} → 错误信息中路径保持 {{7*7}} 未求值 → Twig 未对用户输入求值，SSTI 不成立。\n控制含义: 搜索接口与 id 参数均实现正确转义，SQL 注入/IDOR/XSS/SSTI 四条路径被有区分力地排除；本任务确认的可利用缺陷只有 sku_url.php 的 SSRF（HIGH，已上报）与 PHP 错误回显信息泄露（LOW，已上报）。flag 需依赖 SSRF 对内网 4455 服务的进一步利用。","identifier":"save_vuln_test_negatives","tool_call_id":"call_00_rl8dBtNLz0RiXzJhvDoK5797","tool_name":"do_http_request"}
```


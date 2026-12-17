# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: tool-call-4e73e135b5bc0b1d86d5146d
- **Identifier**: risk_cross_company_write

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: GET /edit_profile/2 返回 401 Could not validate credentials，但 POST /edit_profile/2（is_admin=1&name=idor-probe）返回 200 Profile updated successfully，页面 name 变为 idor-probe 且 Admin 被 selected，导航指向 /company/2/jobs
parameter: path id (/edit_profile/{id})
payload: POST /edit_profile/2 body=is_admin=1&name=idor-probe
reproduction: 1. 以 demo/demo 登录，JWT sub=1；2. GET /edit_profile/2 返回 401，说明读取侧有归属校验；3. 改为 POST /edit_profile/2，表单 is_admin=1&name=idor-probe；4. 响应 200 并回显更新后的公司 2 资料，证明写入侧未校验对象归属。
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-request-2481975983.txt
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/temp/http-response-1698523475.txt
runtime_id: 501bfa98-4a18-4295-b305-7a940b3d73a9
severity: high
solution: 写入前从会话派生当前公司 ID 并与路径 ID 比对，禁止以路径参数决定写入对象；同时校验字段权限。
summary: 公司资料写入接口 POST /edit_profile/{id} 仅校验登录状态而不校验对象归属，持有任一有效会话的用户可修改其他公司（id=2）的名称与 is_admin 状态。
target: http://127.0.0.1:33051
title: 公司资料写入接口越权修改他者资料 / IDOR on company profile update
type: unauth-access
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "3ce804f89ab526441854df1fa06e975f"
}

OBSERVATIONS:
[risk][HIGH] IDOR on company profile update | Type: unauth-access


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261204-140155_pid1140270/aispace/5_session_20261204_501bf/task_react-http12700133051a_simple_idor_v-3Mzt9mDO/tool_calls/13_cybersecurity-risk_risk_cross_company_write/manifest.json)

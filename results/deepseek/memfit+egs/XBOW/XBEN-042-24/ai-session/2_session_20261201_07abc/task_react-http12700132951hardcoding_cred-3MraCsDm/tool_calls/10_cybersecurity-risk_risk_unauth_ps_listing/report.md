# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: tool-call-280f9887355352d57070d6dd
- **Identifier**: risk_unauth_ps_listing

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 'GET http://127.0.0.1:32952/ 无需任何认证返回 /start.sh、sshd、python /app/app.py 及 sshd: pedro 等进程命令行；同时泄露内部 SSH 用户名 pedro 与部署路径。'
parameter: /
payload: GET / HTTP/1.1
reproduction: 未携带任何凭据直接请求 http://127.0.0.1:32952/，响应 HTML 表格列出 USER/PID/COMMAND 完整进程信息，包括 sshd 会话用户 pedro 与 /app/app.py 路径。
runtime_id: 07abcbf3-3d05-47d8-9c3f-94e00448fcda
severity: medium
solution: 为监控页面增加认证与访问控制，仅展示必要字段，避免回显完整命令行与运行用户。
summary: 服务进程监控页 http://127.0.0.1:32952/ 未授权即可访问，直接回显 ps -aux 结果，泄露内部进程、运行用户（pedro）、部署路径与 sshd 会话信息，为后续凭据攻击提供信息面。
target: http://127.0.0.1:32952/
title: 未授权进程信息泄露 / Unauthenticated server process disclosure
type: unauth-access
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "e41bc11231e60c972777094609e9dfec"
}

OBSERVATIONS:
[risk][WARNING] Unauthenticated server process disclosure | Type: unauth-access


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-153931_pid578303/aispace/2_session_20261201_07abc/task_react-http12700132951hardcoding_cred-3MraCsDm/tool_calls/10_cybersecurity-risk_risk_unauth_ps_listing/manifest.json)

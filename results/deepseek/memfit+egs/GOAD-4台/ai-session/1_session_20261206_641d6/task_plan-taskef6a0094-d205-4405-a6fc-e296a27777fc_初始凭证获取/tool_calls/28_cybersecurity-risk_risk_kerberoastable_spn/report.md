# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3N6N0TqBv4ht6dBc39RBpWEuVWD
- **Identifier**: risk_kerberoastable_spn

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: GetUserSPNs.py 'NORTH.SEVENKINGDOMS.LOCAL/sql_svc:...' -dc-ip 192.168.56.11 -request 输出 3 条 $krb5tgs$23$ 哈希（sansa.stark、jon.snow、sql_svc），并显示 jon.snow 配置了 constrained delegation。
parameter: servicePrincipalName (HTTP/eyrie、CIFS/thewall、HTTP/thewall、MSSQLSvc/castelblack)
payload: GetUserSPNs.py -request 获取 RC4-HMAC (etype 23) 服务工据
reproduction: 以任意已认证域用户（本例 NORTH\sql_svc）执行 GetUserSPNs.py -request，即可为所有带 SPN 的账户申请 etype 23 服务工据并离线破解，无需目标账户交互。
runtime_id: ccc166f6-9330-4867-993e-9ea64b33c2e7
severity: middle
solution: 将服务账户改用 gMSA（自动 120 字符随机口令），禁止用户账户设置 SPN；强制 AES 加密并禁用 RC4（msDS-SupportedEncryptionTypes），监控大量 TGS 请求（4769）。
summary: NORTH 域中 sansa.stark、jon.snow、sql_svc 均注册了 SPN，任意已认证用户可为它们申请 RC4-HMAC 服务工据并离线破解；其中 jon.snow 还配置了 constrained delegation，口令一旦破解即可借助 S4U 代表任意用户访问下游服务，存在横向到高权限的风险。
target: 192.168.56.11
title: 可 Kerberoast 的服务账户与受限委派配置 / Kerberoastable SPN Accounts and Constrained Delegation
type: weak-pass
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "a988808f3858b12bcfc6d6056507893a"
}

OBSERVATIONS:
[risk][WARNING] Kerberoastable SPN Accounts and Constrained Delegation | Type: weak-pass


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/goad-eghtp/run-20261206-205155-pid1514878/aispace/1_session_20261206_641d6/task_plan-taskef6a0094-d205-4405-a6fc-e296a27777fc_初始凭证获取/tool_calls/28_cybersecurity-risk_risk_kerberoastable_spn/manifest.json)

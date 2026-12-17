# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["saved_d722f0e96eea8e9e","saved_981d12f98758b49b"],"identifier":"domain_escalation_submit","summary":"域内提权完成：从 robb.stark（DC 本地管理员）提升到域管理员 Administrator 哈希，并掌握 north 域特权组/委派全貌。\n\n1) LDAP 深度枚举（robb.stark NT 哈希绑定 192.168.56.11）：\n- Domain Admins 成员 = eddard.stark + Administrator（2 人）\n- Administrators（DC 本地）= robb.stark、catelyn.stark、eddard.stark、Enterprise Admins、Domain Admins、vagrant、Administrator（7 项）\n- 委派：jon.snow uac=16843264 含 TRUSTED_TO_AUTH_FOR_DELEGATION，SPN=CIFS/thewall、HTTP/thewall；sansa.stark SPN=HTTP/eyrie；sql_svc SPN=MSSQLSvc/castelblack:1433；brandon.stark 含 DONT_REQ_PREAUTH；adminCount=1：Administrator/vagrant/eddard.stark/catelyn.stark/robb.stark。\n\n2) 提权到域管等价：以 robb.stark 哈希建立 .11 管理员 SMB 会话 → RemoteRegistry 取 bootKey=82ee58af282f7f45a0884477f1b4c952 → 读取 DC SAM 得\nAdministrator:500:aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4:::\n再用该哈希 PtH 验证：Pwn3d! NORTH/Administrator -\u003e 192.168.56.11 (C$ admin)、Pwn3d! NORTH/Administrator -\u003e 192.168.56.22 (C$ admin)；对 .10/.12/.23 认证成功但非本地管理员。\n\n3) ADCS（certipy find）：CA=SEVENKINGDOMS-CA（kingslanding.sevenkingdoms.local，Web Enrollment=Disabled），33 模板中 11 启用，已导出 KerberosAuthentication 等模板 EKU/权限/审批字段；因 DNS 不可解析未取到 CA 配置与 SID 映射，ESC1 未被证实可直接滥用。\n\n4) 失败与替代路径（如实记录）：Kerberoast TGS 提取因 impacket 0.13.1 getKerberosTGT 返回 cipher 为 enctype 类、getKerberosTGS 报 TypeError 且无 hashcat/john 而失败，改走 DC 注册表 SAM 读取；svcctl 建服务启动超时（ERROR_SERVICE_REQUEST_TIMEOUT）、WMI Win32_Process 返回 Access Denied(2)、atsvc JobAdd API 参数不兼容、SYSVOL 未发现 GPP cpassword。\n\n证据：\n- escalation_path = saved_d722f0e96eea8e9e（bash，含 Administrator:500 哈希与 Pwn3d 回显）\n- privileged_group_or_ticket = saved_981d12f98758b49b（bash，含 Domain Admins 成员枚举）"}
```


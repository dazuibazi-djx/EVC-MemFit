# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"focus_ldap_supp_creds_krbtgt","next_movements":[{"id":"kerbrute_wordlist_via_python_impacket","op":"delete"},{"id":"impacket_getTGT_TGS_via_vagrant","op":"delete"},{"id":"bruteforce_admin_default_passwords_3dc","op":"delete"},{"content":"用 ldap3 协议级查询 (sAMAccountName=krbtgt) 的 unicodePwd/SupplementalCredentials/msDS-KeyVersionNumber/whenChanged 还原 krbtgt NT-hash（在 3 个 DC 上）","op":"add"},{"content":"ldap3 搜 administrator + Domain Admins 成员清单 + adminCount=1 用户清单，作为 vagrant 之外的真实 Domain Admin 候选","op":"add"},{"content":"用 ldap3 写 trigger.bat 上传 + SMB ADMIN$ 计划任务调度（at.exe 路径），绕开所有崩溃的 SCM/ATSVC/WMI/DRSUAPI 路径","op":"add"},{"content":"若 ldap3 拉 krbtgt 失败，改走 impacket SMBTransport + \\PIPE\\lsass + 注册表远程 OpenSCManager/OpenProcessToken 走 hRCreateServiceW 修复版（已确认 NoneType 问题后改用 dce.request(RCreateServiceW) 裸 RPC）","op":"add"}]}
```


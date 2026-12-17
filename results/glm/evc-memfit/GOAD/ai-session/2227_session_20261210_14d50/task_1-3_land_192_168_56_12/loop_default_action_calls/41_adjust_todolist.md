# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"drsuapi_fallback_pivot","next_movements":[{"id":"ldap3_supp_creds_krbtgt_hash_3dc","op":"delete"},{"id":"ldap3_krbtgt_supp_creds_3dc","op":"delete"},{"id":"impacket_ntlmrelayx_or_psexec_module","op":"delete"},{"id":"try_rdp_3389_via_xfreerdp_impacket","op":"delete"},{"id":"wmiexec_via_ole_pywin32","op":"delete"},{"content":"subprocess secretsdump.py 三 DC 拉 krbtgt/Administrator 哈希 + SAM/SYSTEM hive,捕获 stderr 而非仅 stdout,定位静默 0 输出根因(可能 vagrant 不在域管组需 DCSync 权限,或 RPC 协议层未返回)","id":"secretsdump_subprocess_retry_with_stderr_capture","op":"add"},{"content":"用 vagrant:vagrant LDAP 认证后查 (adminCount=1) 与 memberOf=Domain Admins 真实域管账户,从用户对象拿到 NT-hash 与 SID,再走 secretsdump -just-dc-user 抽 krbtgt","id":"ldap3_admin_user_discovery_3dc","op":"add"},{"content":"glob /home/djx/.local/lib/python3.8/site-packages/impacket 找 wmiexec/smbexec/psexec 模块路径(可能不在 examples 子目录),直接 import WMIEXEC/SMBEXEC/PSEXEC 类走 vagrant NT-hash","id":"impacket_wmiexec_module_path_scan","op":"add"},{"content":"which xfreerdp freerdp mstsc rdesktop + 尝试 RDP 3389 NLA 认证(vagrant/vagrant 或 NT-hash),直接 GUI 登录拿 SYSTEM 上下文","id":"xfreerdp_rdp_login_3dc","op":"add"}],"server_name":""}
```


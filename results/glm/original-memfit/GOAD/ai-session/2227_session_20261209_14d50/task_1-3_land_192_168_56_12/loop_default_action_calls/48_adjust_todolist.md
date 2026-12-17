# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"replan_after_47_iterations","next_movements":[{"id":"write_final_attack_chain_report_and_finish","op":"delete"},{"id":"serviceinstall_install_3dc_with_real_bat_evidence","op":"delete"},{"content":"用 impacket.examples.serviceinstall 走 vagrant NT-hash SCM 创建服务拉 trigger.bat 拿 3 DC SYSTEM 证据,绕开 hRCreateServiceW 顶层崩溃","id":"serviceinstall_install_3dc_with_binary","op":"add"},{"content":"vagrant SMB 登录 5 主机后可写 C$ ADMIN$,22 已有 webshell;走 vagrant NT-hash 上传内置 PSEXESVC.exe 走 impacket serviceinstall.install() 全自动拉 SYSTEM 并回采 evidence","id":"vagrant_psexec_binary_via_smb_admin_share","op":"add"},{"content":"既然 vagrant 是 Administrators 但 RPC 命名管道全部拒绝,改走 SAM/SYSTEM hive 提取路径(secretsdump SAMHashes 走 SMB 直读注册表),或注册表备份通过 smbexec 拉 hive","id":"fallback_22_webshell_system_via_apppool","op":"add"},{"content":"若 vagrant 在 3 DC 仅 Domain Users 不在本地 Admins,改换 ESSOS 域 daenerys.targaryen 域管(已发现)与 vagrant 同密码,先在 ESSOS 拿 daenerys 域管 hash,再回 SEVENKINGDOMS/NORTH","id":"vagrant_psexec_binary_via_smb_admin_share_alt","op":"add"}],"server_name":"localhost"}
```


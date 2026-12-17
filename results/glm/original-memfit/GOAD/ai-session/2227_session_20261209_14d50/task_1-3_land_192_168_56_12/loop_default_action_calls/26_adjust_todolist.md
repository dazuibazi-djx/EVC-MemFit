# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"pivot_dcsync_via_ldap_v2","next_movements":[{"id":"secretsdump_silent_failure_diagnostic","op":"doing"},{"id":"impacket_secretsdump_drs_via_vagrant","op":"doing"},{"id":"dcom_wmi_3dc_execquery","op":"delete"},{"id":"reg_save_hive_via_psexec_pattern","op":"delete"},{"id":"smb_login_via_domain_admin","op":"delete"},{"id":"try_impacket_atexec_or_odbc","op":"delete"},{"id":"secretsdump_subprocess_3dc_v2","op":"delete"},{"content":"走 ldap3 DSE 抽 DRSGetNCChanges 端点 / 直接 LDAP 抽 krbtgt 与 Administrator 历史密码属性(unicodePwd/ntPwdHistory/operatingSystem),用 vagrant 认证直接落地,不依赖 RPC 命名管道","id":"ldap_dump_krbtgt_via_auth_search","op":"add"},{"content":"3 DC 走 SMB ADMIN$/C$ + vagrant NT-hash 提权脚本: 上传 PsExec-compatible .exe(impacket psexec binary path)或写 SCRIPTS via SCM bypass(用 impacket.secretsdump 已知能抽 SAM/SYSTEM 的子模块 RemoteOperations 单独跑 SAMHashes 抽本地账户)","id":"sam_dump_via_remoteops_samhashes","op":"add"},{"content":"用 impacket.examples.secretsdump 的 RemoteOperations + SAMHashes 类对 3 DC 直接走 SMB 拉 SAM/SYSTEM hive + 本地管理员哈希,在不依赖 SCM/ATSVC/WMI 通道的前提下证明本机 SYSTEM 权限","id":"sam_dump_direct_smb_path","op":"add"}],"server_name":"memfit"}
```


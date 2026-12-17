# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 切到 22 SYSTEM 抽 23 本地管理员

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"切到 22 SYSTEM 抽 23 本地管理员","identifier":"1-7_pivot_22_to_23_fall_back","next_movements":[{"id":"land_23_via_smbconnection_dce_rpc","op":"delete"},{"id":"land_23_via_webshell_or_22_pivot","op":"delete"},{"id":"fix_dce_rpc_transport_for_23_scmr","op":"delete"},{"id":"land_23_via_smbtransport_with_login_kwargs","op":"delete"},{"id":"pivot_22_system_to_dump_23_local_admins","op":"doing"},{"content":"用 22 已落地 SYSTEM 通过 impacket-atx/schtasks/SMB 调 secretsdump 抽 23 机器账户本地管理员哈希,再走 PtH 在 23 落 SYSTEM","id":"pivot_22_secretsdump_remote_23","op":"add"},{"content":"走 22 SYSTEM 在 23 上以本地管理员身份拉 SCMR（用 22 上传到 23 共享或 PsExec 二进制中转）","id":"remote_scmr_via_22_system_psexec_binary","op":"add"},{"id":"try_23_winrm_5985_evil_winrm","op":"skip"}],"server_name":"Memfit"}
```


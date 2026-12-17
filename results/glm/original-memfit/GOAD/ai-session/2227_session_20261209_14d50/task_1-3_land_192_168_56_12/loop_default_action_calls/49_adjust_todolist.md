# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 切范式:scmr顶层全崩溃,改用impacket serviceinstall.install()走PSEXESVC.exe二进制自动拉SYSTEM

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"切范式:scmr顶层全崩溃,改用impacket serviceinstall.install()走PSEXESVC.exe二进制自动拉SYSTEM","identifier":"task_1_3_strategy_pivot_to_binary_psexec","next_movements":[{"id":"vagrant_psexec_binary_via_smb_admin_share_alt","op":"delete"},{"id":"serviceinstall_install_3dc_with_binary","op":"delete"},{"id":"vagrant_psexec_binary_via_smb_admin_share","op":"delete"},{"id":"fallback_22_webshell_system_via_apppool","op":"delete"},{"content":"用impacket.examples.serviceinstall.install()走vagrant NT-hash上传PSEXESVC.exe二进制SCM创建服务,拿3 DC SYSTEM证据(whoami/reg save SAM.SYSTEM.SECURITY三件套)","id":"psexec_via_remcomsvc_binary_3dc","op":"add"},{"content":"放弃scmr顶层hR*,改用impacket serviceinstall.install()走PSEXESVC.exe二进制自动拉SYSTEM,或上传原版remcomsvc.exe二进制后用impacket psexec sample code SCM流程","id":"smb_direct_exec_trigger_via_svc","op":"add"},{"content":"若3 DC SCM仍不通,先在22/23上拿SYSTEM(iis apppool的DefaultAppPool提权到NT AUTHORITY\\SYSTEM用SweetPotato/JuicyPotato或sandbox-escape),22已有webshell+可写C$,22/23走SMB psexec","id":"pivot_to_22_23_system_first","op":"add"}]}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"cleanup_todo_after_scmr_exhausted","next_movements":[{"id":"hRCreateServiceW_arg_signature_fix","op":"delete"},{"id":"scmr_correct_callable_path","op":"delete"},{"id":"scm_psexec_vagrant_3dc_running","op":"delete"},{"id":"fallback_psexec_via_smbexec","op":"delete"},{"id":"system_evidence_on_3dc","op":"delete"},{"id":"secretsdump_via_main_3dc","op":"delete"},{"id":"fix_secretsdump_api","op":"delete"},{"id":"mkdir_evidence_dir_first","op":"delete"},{"id":"use_RCreateServiceW_raw_rpc","op":"delete"},{"id":"scm_putfile_path_debug","op":"delete"},{"content":"切到 impacket.dcerpc.v5.dcom.wmi 范式或 DRSUAPI 直接拉 NT-hash 与 SYSTEM 证据,绕开 hRCreateServiceW int 崩溃","id":"pivot_wmi_dcom_or_smbexec","op":"add"},{"content":"用 impacket.examples.secretsdump 内部 NTDSHashes 类 + RemoteOperations 直接 dump 哈希,不走 main()","id":"direct_ntds_dump_via_classes","op":"add"},{"content":"在 3 DC 上用 vagrant NT-hash 走 SMB ADMIN$ + schtasks 远程计划任务拉起 trigger.bat 拿 SYSTEM 证据 (绕开 SCM)","id":"schtasks_at_3dc_fallback","op":"add"}],"server_name":"task_1-3"}
```


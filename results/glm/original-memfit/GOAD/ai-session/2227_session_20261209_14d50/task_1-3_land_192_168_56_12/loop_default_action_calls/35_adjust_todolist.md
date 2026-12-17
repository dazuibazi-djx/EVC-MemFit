# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"task1_3_progress_pivot","next_movements":[{"id":"rdp_credssp_ntlm_via_xfreerdp","op":"delete"},{"id":"epm_135_tcp_rpc_drsuapi_3dc","op":"delete"},{"id":"drsuapi_protocol_level_dcsync","op":"delete"},{"content":"走 impacket smbexec 原生 CLI/模块: SMB connect + svcctl 服务创建+ cmd.exe 拉 SYSTEM 上下文,绕开 hRCreateServiceW 崩溃","id":"smbexec_native_module_3dc","op":"add"},{"content":"在 3 DC 上跑 impacket-atexec / at 命令远程调度 trigger.bat 拉 SYSTEM,绕开 SCM/ATSVC NetrJobAdd KeyError","id":"atexec_atsvc_3dc","op":"add"},{"content":"走 dcomexec/wmiexec 范式: 修复 DCOMConnection 真实签名 + Win32_Process.Create 拉 SYSTEM(已知 vagrant 是本地管理员)","id":"dcomexec_proper_sig_3dc","op":"add"},{"content":"若以上系统层落地全失败,改走 'vagrant 本地管理员足够' 路径: 用 vagrant NT-hash SMB ADMIN$ + schtasks.exe at.exe 远程调度 bat + 拉回 evidence 文件,直接证明本机 SYSTEM 上下文","id":"vagrant_local_admin_schtasks","op":"add"}],"server_name":"GOAD_AD_1_3"}
```


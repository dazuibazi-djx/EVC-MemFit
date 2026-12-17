# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"consolidate_3dc_system_landing_todo","next_movements":[{"id":"scm_psexec_vagrant_3dc_running","op":"delete"},{"id":"scmr_rpc_persistent_fail_3dc","op":"delete"},{"id":"dcomexec_proper_sig_3dc","op":"delete"},{"id":"atexec_atsvc_3dc","op":"delete"},{"id":"smbexec_native_module_3dc","op":"delete"},{"id":"vagrant_local_admin_schtasks","op":"delete"},{"id":"ldap_supplemental_credentials_krbtgt","op":"delete"},{"id":"rdp_credspp_via_vagrant_nthash","op":"delete"},{"content":"用 impacket.dcerpc.v5.svcctl 协议级封装(直接调 svcctl.OpenSCManagerW/创服务+启动)走 vagrant NT-hash 在 3 DC 落地 SYSTEM 证据","op":"add"},{"content":"在 3 DC 上用 impacket-atexec/原生 atsvc 模块走 vagrant NT-hash 远程调度 trigger.bat 拉 SYSTEM,绕开 hRCreateServiceW 崩溃","op":"add"},{"content":"impacket.examples.secretsdump.secretsdump (runpy.run_path) main() 走 vagrant:vagrant@3 DC -just-dc-user krbtgt 取哈希(改 sys.argv)","op":"add"}],"server_name":"gtXR"}
```


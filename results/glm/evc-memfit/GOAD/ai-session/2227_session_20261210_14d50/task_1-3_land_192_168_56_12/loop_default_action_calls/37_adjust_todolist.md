# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"1-3_reset_to_ldap_path","next_movements":[{"content":"走 ldap3 协议级拉 krbtgt 与 administrator 用户的 supplementalCredentials + unicodePwd 属性, 解析 Kerberos 结构化凭据还原 NT-hash, 绕开所有 RPC 命名管道与 EPM 135 路径","id":"ldap3_supp_creds_krbtgt_hash_3dc","op":"add"},{"content":"用 vagrant/vagrant 在 3 DC LDAP 认证后查 (memberOf=Domain Admins) 与 (adminCount=1) 用户清单, 找出真正的 Domain Admin (如 administrator), 再用其 NT-hash 走 impacket-smbexec/secretsdump -just-dc-user 落 SYSTEM","id":"ldap3_pth_to_dc_22_23","op":"add"},{"content":"直接 import impacket.examples.psexec 走 vagrant NT-hash + SMB ADMIN$ 落地 cmd.exe 拿 SYSTEM, 绕开 hRCreateServiceW 顶层崩溃路径, 优先用 impacket/examples/services.py 内的 RCreateServiceW 流程","id":"impacket_psexec_native_module_3dc","op":"add"},{"content":"直接 import impacket.examples.smbexec 走 vagrant NT-hash + SMB svcctl, 使用 examples 内置 _start_smbegexec 流程而非 scmr.hR* 顶层封装","id":"impacket_smbexec_native_module_3dc","op":"add"}],"server_name":"task_1-3"}
```


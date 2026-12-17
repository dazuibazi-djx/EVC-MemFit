# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"synthesize_1_3_status_and_pivot","next_movements":[{"content":"改用更稳的纯 SMB + 远程服务路径：先 SMB mkdir 'C:\\evidence' 与 putFile trigger.bat 走 vagrant NT-hash,然后走 impacket.secretsdump 内部 RemoteOperations.getServiceHandle 拿 svcctl,或直接 TCP 135 EPM 解析 DRSUAPI 后切到 LDAP supplementalCredentials 拉 krbtgt NT-hash","id":"smb_admin_share_create_service_workdir_exe","op":"add"},{"content":"走 ldap3 vagrant:vagrant 认证后 ldap.search 查 krbtgt 用户的 supplementalCredentials / unicodePwd / msDS-AllowedToDelegateTo,直接通过 LDAP 协议拉 NT-hash,不依赖 DRSUAPI/SAMR 命名管道","id":"ldap_supplemental_credentials_krbtgt","op":"add"},{"content":"3389 RDP 通道走 xfreerdp / rdesktop + NTLM-hash 登录,在已能 vagrant NT-hash 认证的前提下绕过 RPC 命名管道全部崩溃路径,直接拿 GUI 会话落地 SYSTEM(若 vagrant 是本地管理员)","id":"rdp_credssp_ntlm_via_xfreerdp","op":"add"}],"server_name":"memfit"}
```


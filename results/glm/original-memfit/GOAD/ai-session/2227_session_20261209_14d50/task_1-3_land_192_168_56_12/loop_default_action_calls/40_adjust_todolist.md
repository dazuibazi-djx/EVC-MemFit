# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"pivot_ldap_path_3dc","next_movements":[{"content":"走 ldap3 vagrant:vagrant 认证后查 krbtgt/Administrator 的 supplementalCredentials + unicodePwd + msDS-AllowedToDelegateTo,解析 Kerberos 结构化凭据还原 NT-hash","id":"ldap3_krbtgt_supp_creds_3dc","op":"add"},{"content":"impacket.examples 已确认仅有 secretsdump.py,直接 import 内部 _execute_dump 子函数或用 impacket 源码里的 psexec/wmiexec 模块,从 examples 目录扫描可导入模块","id":"impacket_ntlmrelayx_or_psexec_module","op":"add"},{"content":"3389 RDP 通道走 xfreerdp 或 freerdp + vagrant NT-hash(PtH via NLA)直接 GUI 登录,绕开 RPC 命名管道全崩溃路径","id":"try_rdp_3389_via_xfreerdp_impacket","op":"add"},{"content":"放弃 impacket DCOMConnection,改走 win32com 客户端 / pywin32 或直接 impacket-impacket.wmiexec.WMIEXEC 类(在 impacket 0.13.1 中可能位于 impacket.examples.wmiexec 之外)","id":"wmiexec_via_ole_pywin32","op":"add"}]}
```


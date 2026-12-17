# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_1_7_accept_pivot_alternative","next_movements":[{"content":"通过 22 已落地 SYSTEM 走 secretsdump 抽 23 机器账户与本地管理员 NT-hash，再 PtH 落 23 SYSTEM","id":"pivot_22_secretsdump_remote_23","op":"doing"},{"content":"废弃：Webshell 路径仅限 22，23 无 Webshell 入口","id":"land_23_via_webshell_or_22_pivot","op":"delete"},{"content":"废弃：SMBConnection 无 get_dce_rpc 方法，impacket 0.13.1 不支持","id":"land_23_via_smbconnection_dce_rpc","op":"delete"},{"content":"废弃：transport.SMBTransport 句柄类型不匹配持续崩溃","id":"fix_dce_rpc_transport_for_23_scmr","op":"delete"},{"content":"废弃：gaierror [-8] Servname not supported 持续触发","id":"land_23_via_smbtransport_with_login_kwargs","op":"delete"},{"content":"废弃：22→23 UNC 路径 bat 触发后未落 C:\\evidence_v23 目录","id":"land_23_v6_all_share_pivot","op":"delete"},{"content":"在攻击机本地用 22 SYSTEM hive 解密 SAM 拿本地账户 NT-hash，再分别试 23 登录","id":"secretsdump_22_pivot_to_23_direct","op":"add"},{"content":"vagrant/Administrator 在 GOAD 多主机本地管理员密码复用, 22 SAM 解出的 NT-hash 可能在 23 可用","id":"try_23_local_admin_nthash_in_22_sam","op":"add"},{"content":"用 22 SAM 解析出的 DRAGONSTONE$ 或本地管理员 NT-hash 走 SMB login .23 + SCMR 落 SYSTEM","id":"land_23_via_dragonstone_localadmin_pth","op":"add"}],"server_name":"yakit"}
```


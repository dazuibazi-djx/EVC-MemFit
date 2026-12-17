# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: AS-REQ 编码层两轮失败，切换到已验证的 vagrant 凭据做凭据认证路径

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"AS-REQ 编码层两轮失败，切换到已验证的 vagrant 凭据做凭据认证路径","identifier":"asrep_strategy_pivot","next_movements":[{"content":"手工 AS-REQ 编码两轮崩溃（KDCOptions/BitString 标签冲突），黑盒无响应；改用凭据认证路径推进","id":"asrep_roast_brandon_missandei","op":"delete"},{"content":"impacket 原生 krb5.asn1 手工 AS-REQ 链路 0 hits，编码层多次崩溃","id":"asrep_roast_krb5_native","op":"delete"},{"content":"impacket.examples.* 模块和 CLI 入口均不存在（仅 secretsdump.py 可用）","id":"impacket_correct_module_path","op":"delete"},{"content":"vagrant/vagrant 已在三 DC 验证通过，立即尝试 192.168.56.22/23 的 SMB(impacket) 与 WinRM 5985 登录","id":"smb_22_23_default_cred","op":"doing"},{"content":"用 impacket.krb5.kerberosv5.getKerberosTGT 拿 vagrant TGT，再 getKerberosTGS 取每个 SPN 用户的 TGS，写 /tmp/loot/kerb_*.txt 走 hashcat 13100","id":"kerberoast_via_tgt","op":"add"},{"content":"用 secretsdump.py vagrant:vagrant@DC -just-dc-user krbtgt 验证 DCSync 通道并抽 krbtgt 哈希（若三个域互相无信任则各做一次）","id":"dcsync_or_secretsdump_vagrant","op":"add"}],"server_name":""}
```


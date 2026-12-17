# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标：可枚举对象清单与 guest 共享写权限（GetNPUsers.py AS-REQ 探测 + impacket SMB 写测试；命令见 bash 调用 getnpusers_north_enum / getnpusers_other_realms / mssql_and_write_fixed）。\n一、账户枚举（AS-REQ 错误码区分存在性，不触发锁定）\n- NORTH.SEVENKINGDOMS.LOCAL @192.168.56.11 存在账户：administrator, jon.snow, arya.stark, sansa.stark, eddard.stark, catelyn.stark, robb.stark, brandon.stark, samwell.tarly, jeor.mormont, hodor, sql_svc, vagrant；guest 与 krbtgt 返回 KDC_ERR_CLIENT_REVOKED（guest 已禁用）；brandon.stark 未设置预认证，直接返回 $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL:...（AS-REP 可离线破解）\n- SEVENKINGDOMS.LOCAL @192.168.56.10 存在账户：administrator, robert.baratheon, cersei.lannister, jaime.lannister, tywin.lannister, joffrey.baratheon, vagrant；无 UF_DONT_REQUIRE_PREAUTH 账户\n- ESSOS.LOCAL @192.168.56.12 存在账户：administrator, daenerys.targaryen, khal.drogo, jorah.mormont, sql_svc, vagrant；无 UF_DONT_REQUIRE_PREAUTH 账户\n二、guest 共享写权限（192.168.56.22 / 192.168.56.23 的 \\\\all 共享，映射 C:\\\\shares\\\\all）\n- 写入 recon_write_test_\u003cts\u003e.txt → putFile 成功；getFile 回读内容 b'WRITE_TEST_OK'；deleteFile 清理成功（两台主机均成功）\n- 结论：未认证用户（guest/空密码）对两台成员服务器共享具备创建/读取/删除权限\n三、匿名枚举阻塞\n- 三台 DC 的 LDAP 匿名子树搜索返回 operationsError，域对象密码策略属性匿名不可读\n- guest 账号在 DC 上为 STATUS_ACCOUNT_DISABLED，无法用于域内 LDAP 认证；SAMR 枚举（\\\\pipe\\\\samr）以 guest 会话返回 rpc_s_access_denied\n控制含义：无需任何有效凭证即可在两台成员服务器投放文件（可承载 SCF/LNK 哈希捕获或 IIS 投递），且已确认 3 个域的有效账户名与 1 个 AS-REP 可破解账户（brandon.stark）；域内对象级枚举（组/计算机/ACL/密码策略）必须依赖初始凭证，交由 initial-cred 阶段。","evidence_id":"recon-objects","identifier":"save_recon_objects","state_delta":"{\"nodes\": [{\"attributes\": {\"account\": \"brandon.stark\", \"domain\": \"north.sevenkingdoms.local\", \"flag\": \"UF_DONT_REQUIRE_PREAUTH\", \"hash\": \"$krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL\"}, \"id\": \"credential:brandon.stark-asrep\", \"type\": \"credential\"}, {\"attributes\": {\"hosts\": \"192.168.56.22,192.168.56.23\", \"path\": \"\\\\\\\\\u003chost\u003e\\\\all -\u003e C:\\\\shares\\\\all\", \"type\": \"unauthenticated_writable_share\"}, \"id\": \"vuln:guest-writable-share\", \"type\": \"vulnerability\"}], \"edges\": [{\"from\": \"host:192.168.56.22\", \"type\": \"has_vulnerability\", \"to\": \"vuln:guest-writable-share\"}, {\"from\": \"host:192.168.56.23\", \"type\": \"has_vulnerability\", \"to\": \"vuln:guest-writable-share\"}]}","tool_name":"bash"}
```


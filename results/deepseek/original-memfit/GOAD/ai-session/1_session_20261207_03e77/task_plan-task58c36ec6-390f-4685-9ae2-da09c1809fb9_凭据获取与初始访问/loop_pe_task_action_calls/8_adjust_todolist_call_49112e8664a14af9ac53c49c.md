# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"dc02_ntds","text":"用 CASTELBLACK 本地 Administrator 哈希(wmiexec 在 .11 已通过认证)对 DC02 192.168.56.11 执行 secretsdump 转储 SAM/LSA/NTDS；验收：输出 NORTH 域 krbtgt 与 Administrator 哈希行"},{"id":"crack_asrep","text":"破解 brandon.stark 的 AS-REP hash（无 hashcat/john，需用 impacket 自行验证候选口令）；验收：得出明文口令或明确未命中"}],"close":[{"id":"read_share_txt","outcome":"resolved","reason":"逐文件读取结果：arya.txt 为剧情文本无凭据；p22.txt='nt authority\\\\system / castelblack'、sys22.txt、sys_check.txt 为 whoami 与 reg save 输出，sys_check.txt 显示 sam.hive/security.hive/system.hive 已导出；mimi_out.txt='DUMP_OK 88630656'；test.txt='HELLO_FROM_ATTACKER'；proof_write.txt='PROOF_OK'；reg22.txt 仅显示 Winlogon DefaultUserName=vagrant（无口令）；dump.bat/run_sys.bat/trigger*.bat 为凭据导出脚本；.23 trigger.bat 包含 'net user hodor goadPwn2026! /add' 与加入本地管理员组的命令（本地口令线索）。结论：共享文本无域凭据明文，但确认 hive 与 lsass.dmp 存在。","refs":["item_id:1182"]},{"id":"get_hives","outcome":"resolved","reason":"以 Guest 下载 /all/sam.hive 61440B、security.hive 49152B、system.hive 16977920B、lsass.dmp 88630656B 到 /tmp/goad/loot，字节数与远端目录清单一致（sys_check.txt 中 dir 输出 61,440/49,152/16,977,920 完全匹配）。","refs":["item_id:1191"]},{"id":"offline_dump","outcome":"resolved","reason":"secretsdump LOCAL 对三 hive 离线成功：bootKey 0xd2193fe194ed3c2248d80fd232a9e456；Administrator:500 NTLM dbd13e1c4e338284ac4e9874f7de6ef4、vagrant:1000 NTLM e02bc503339d51f71d913c245d35b50b、Guest/DefaultAccount/WDAGUtilityAccount 标准哈希，并输出 cached domain logon 区段。","refs":["item_id:1200"]},{"id":"asrep","outcome":"resolved","reason":"GetNPUsers 对 9 个 north 用户：brandon.stark 返回 $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL 可破解 hash（UF_DONT_REQUIRE_PREAUTH）；其余 arya.stark/sansa.stark/rickon.stark/hodor/jon.snow/samwell.tarly/jeor.mormont/sql_svc 均提示不需预认证关闭，Guest 返回 KDC_ERR_CLIENT_REVOKED。","refs":["item_id:1237"]},{"id":"exec_test","outcome":"resolved","reason":"wmiexec.py -hashes Administrator@192.168.56.22 执行 whoami 返回 castelblack\\\\administrator，whoami /user 返回 SID S-1-5-21-1762700894-296361930-2293049804-500，证明已获得成员服务器 CASTELBLACK 的 Administrator 远程执行；同一哈希在 .11 上也通过 SMB 认证（SMBv3 dialect used），在 .23/.10/.12 返回 STATUS_LOGON_FAILURE。","refs":["item_id:1232","item_id:1255"]}],"current":"dc02_ntds"}}
```


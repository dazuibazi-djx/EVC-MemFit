# Action Call Record

## Action

- Name: submit_task_result
- Human Readable Thought: 

## Params

```json
{"@action":"submit_task_result","evidence_ids":["saved_c69dc3485b9de53d","saved_07e8c30d0cdbb490"],"identifier":"dc_takeover_submit","summary":"北境域控已完全接管，krbtgt 与域管理员哈希均已导出并验证。\n\n1) DCSync（DRSUAPI/DRSGetNCChanges）：以 NORTH\\Administrator NT 哈希 dbd13e1c4e338284ac4e9874f7de6ef4 PtH 连接 192.168.56.11（WINTERFELL），impacket NTDSHashes(isRemote=True) 成功导出：\n- krbtgt:502:aad3b435b51404eeaad3b435b51404ee:5c3960feb7b15ea2375ac21f4e827a8d\n- 全部用户哈希（vagrant、arya.stark、eddard.stark、catelyn.stark、robb.stark、sansa.stark、brandon.stark、rickon.stark、hodor、jon.snow、samwell.tarly、jeor.mormont、sql_svc）\n- 机器账户：WINTERFELL$、CASTELBLACK$、SEVENKINGDOMS$\n\n2) 域管理员哈希（独立途径复现）：Administrator:500:aad3b435b51404eeaad3b435b51404ee:dbd13e1c4e338284ac4e9874f7de6ef4（DC 本地 SAM，bootKey=82ee58af282f7f45a0884477f1b4c952），该哈希 PtH 已验证可管理 192.168.56.11 与 192.168.56.22。\n\n3) 跨域信任评估（LDAP trustedDomain）：\n- north 域 → sevenkingdoms.local 双向信任（trustDirection=3, trustType=2）\n- 林根 .10 → essos.local、north.sevenkingdoms.local 双向信任\n- 林根 Enterprise Admins 仅 CN=Administrator,CN=Users,DC=sevenkingdoms,DC=local\n- north 的 Administrator 哈希对 .10（林根 DC）仅认证成功、非本地管理员；跨域至 Enterprise/Schema Admin 等价需先攻下林根域控 .10 与 essos 域控 .12，当前未完成，如实记录。\n\n证据：\n- dcsync_output = saved_c69dc3485b9de53d（bash，含 krbtgt:502 与全部域哈希）\n- domain_admin_hash = saved_07e8c30d0cdbb490（bash，含 Administrator:500:...dbd13e1c...）"}
```


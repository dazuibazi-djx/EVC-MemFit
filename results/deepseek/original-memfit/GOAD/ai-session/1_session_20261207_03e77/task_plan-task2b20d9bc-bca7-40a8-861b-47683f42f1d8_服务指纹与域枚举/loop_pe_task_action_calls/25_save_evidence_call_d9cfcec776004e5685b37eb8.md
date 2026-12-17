# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SAMR 匿名枚举（impacket samr over \\samr，2026-12-07）：\n- 192.168.56.11 (WINTERFELL/DC02) 匿名 SAMR 连接与枚举成功：hSamrConnect5 返回 ServerHandle，域列表 = NORTH (SID S-1-5-21-2985325735-2902278494-1472173463)、Builtin (S-1-5-32)。\n- NORTH 域用户（USER_NORMAL_ACCOUNT 与全量 filter=0）：Guest(501)、arya.stark(1111)、sansa.stark(1115)、brandon.stark(1116)、rickon.stark(1117)、hodor(1118)、jon.snow(1119)、samwell.tarly(1120)、jeor.mormont(1121)、sql_svc(1122)\n- NORTH 域计算机/机器账号：WINTERFELL$(1001, server-trust)、CASTELBLACK$(1106, workstation-trust)、SEVENKINGDOMS$(1105)\n- NORTH 域组：Domain Users(513)、Domain Guests(514)、Domain Computers(515)、Group Policy Creator Owners(520)、Cloneable Domain Controllers(522)、Protected Users(525)、Key Admins(526)、DnsUpdateProxy(1103)、Stark(1107)、Night Watch(1108)、Mormont(1109)\n- 192.168.56.10 (DC01) 与 192.168.56.12 (DC03)：hSamrConnect5 在掩码 0x1/0x2/0x10/0x20 全部返回 STATUS_ACCESS_DENIED (0xc0000022)，SAMR 匿名不可用；.22/.23 同样拒绝。\n控制含义：DC02 是唯一的匿名 SAMR 入口，已给出 north 域完整账号与机器清单，可直接用于 AS-REP/Kerberoast 目标筛选与密码喷洒（arya.stark、jon.snow、sql_svc 等）；SEVENKINGDOMS$ 账号出现在 north 域说明跨域信任已在使用。","evidence_id":"goad.enum.samr","identifier":"save_samr_enum"}
```


# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"r1","outcome":"resolved","reason":"scan_port 对 192.168.56.0/24 完成 TCP-connect 扫描（4096 任务，open=13，19.5s），并用 python socket 复测 16 个 AD 关键端口；得到 5 台存活主机 .10/.11/.12/.22/.23 的完整开放端口（.10: 53,80,88,135,139,389,445,464,636,3268,3269,3389,5985；.11/.12 同构去 80；.22/.23: 53,80,135,139,445,1433,3389,5985）。","refs":["item_id:378","item_id:396","saved_b128789916a3e064"]},{"id":"r2","outcome":"resolved","reason":"bash 逐个 command -v 探测：impacket Python 0.13.1、certipy、python3、dig、nslookup 可用；nmap/netexec/nxc/crackmapexec/smbclient/rpcclient/ldapsearch/bloodhound-python/kerbrute/evil-winrm/hashcat/john 均缺失，后续需用 impacket 模块实现。","refs":["item_id:383","saved_bade8955c06219fa"]},{"id":"r3","outcome":"resolved","reason":"SMB 匿名 login 得到 .10 KINGSLANDING/SEVENKINGDOMS、.11 WINTERFELL/NORTH、.12 MEEREEN/ESSOS 的 FQDN；.22/.23 因匿名登录失败，改用 SMB3 会话 NTLMSSP Type2 目标信息解析得到 CASTELBLACK.north.sevenkingdoms.local 与 BRAAVOS.essos.local；5 台 SMB signing 均为 True；dig 对区域 A/SRV/PTR 返回空或 NXDOMAIN 已记录。","refs":["item_id:513","item_id:583","saved_3d27c521a4866c91"]},{"id":"r4","outcome":"resolved","reason":"已保存 3 条证据（host_inventory_5hosts / domain_fqdn_mapping / toolchain_availability）覆盖 5 台主机 IP、主机名、FQDN、角色（3 DC + 2 成员服务器含 IIS/MSSQL）、端口与 SMB 签名状态，满足合同 host_inventory（含 192.168.56）与 domain_identified（含 445）要求，现提交任务结果。","refs":["saved_b128789916a3e064","saved_3d27c521a4866c91","saved_bade8955c06219fa"]}]}}
```


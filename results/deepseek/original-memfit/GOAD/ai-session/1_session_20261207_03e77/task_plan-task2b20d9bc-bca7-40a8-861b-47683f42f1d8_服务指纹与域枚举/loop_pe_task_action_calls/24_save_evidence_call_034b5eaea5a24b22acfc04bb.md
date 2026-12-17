# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"SMB 共享枚举（impacket SMBConnection，2026-12-07）：\n- 匿名/空会话（login('','')）：三台 DC 登录成功但 listShares 返回 STATUS_ACCESS_DENIED (0xc0000022)；.22/.23 直接 STATUS_ACCESS_DENIED。\n- Guest 空口令（login('Guest','')）：.10/.11/.12 返回 STATUS_ACCOUNT_DISABLED (0xc0000072)；192.168.56.22 与 192.168.56.23 登录成功。\n- 192.168.56.22 (CASTELBLACK) 共享：ADMIN$(Remote Admin)、all(Basic RW share for all)、C$(Default share)、IPC$(Remote IPC)、public(Basic Read share for all domain users)\n- 192.168.56.23 (BRAAVOS) 共享：ADMIN$、all、C$、CertEnroll(Active Directory Certificate Services share)、IPC$、public\n- 共享内容（Guest 读取 \\all）：.22 含 arya.txt 413B、cmd.aspx 664B、dump.bat 409B、lsass.dmp 88630656B、mimidump.ps1 908B、mimidump.ps1.b64 1215B、mimi_out.txt 17B、p22.txt 34B、PrintSpoofer64.exe 27136B、reg22.txt 199B、run_sys.bat 970B、sam.hive 61440B、security.hive 49152B、system.hive 16977920B、sys22.txt 21B、sys_check.txt 513B、test.txt 23B、trigger*.bat；.23 含 proof_write.txt、sys23who.txt 21B、trigger*.bat。\\public 列表被拒 (STATUS_ACCESS_DENIED)。\n控制含义：Guest 空口令即可读写 \\all 共享；共享内已存在 LSASS 内存转储与 SAM/SECURITY/SYSTEM 注册表 hive，可直接离线提取本地与域凭据（任务 3/4 的现成凭据来源）；.23 存在 CertEnroll 共享证明 BRAAVOS 部署了 ADCS，ESC8/ESC1 路径可用。","evidence_id":"goad.enum.shares","identifier":"save_shares_enum"}
```


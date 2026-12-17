# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r7","text":"枚举 SRV02/SRV03 上 guest 可读共享（all/public/CertEnroll）的文件内容，寻找凭证、脚本、配置文件等可利用信息；验收：列出文件清单并读取可疑文件内容"},{"id":"r8","text":"对 guest 可写共享（SRV02/SRV03 的 all）验证写权限并评估 SCF/LNK 哈希捕获与文件投递可行性；验收：写入测试文件成功或失败的一手结果（仅写入无害验证文件）"}],"close":[{"id":"r3","outcome":"resolved","reason":"端口与服务指纹已获得：10/11/12 为域控（LDAP RootDSE 返回 kingslanding/winterfell/meereen + Kerberos 88 + GC 3268），22/23 为成员服务器（CASTELBLACK/BRAAVOS，1433 MSSQL）；SMB 签名均为 required；新增发现 BRAAVOS 含 CertEnroll 共享（ADCS）。","refs":["item_id:583","item_id:613"]},{"id":"r4","outcome":"resolved","reason":"域名与 DC 映射已由 LDAP RootDSE 一手证据确认：sevenkingdoms.local(KINGSLANDING/.10)、north.sevenkingdoms.local(WINTERFELL/.11)、essos.local(MEEREEN/.12)；DNS 对 SOA/SRV/PTR 全返 NXDOMAIN 不可用。已落档 evidence recon-domain。","refs":["item_id:583","item_id:591"]}],"current":"r5"}}
```


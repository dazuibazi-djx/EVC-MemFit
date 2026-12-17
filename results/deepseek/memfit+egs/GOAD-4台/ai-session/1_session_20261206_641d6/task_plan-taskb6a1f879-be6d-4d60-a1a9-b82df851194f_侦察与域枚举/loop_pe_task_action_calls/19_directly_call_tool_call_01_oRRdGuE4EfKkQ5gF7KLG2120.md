# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"impacket SMBConnection login('guest','') 成功；listShares 返回 ADMIN$/C$/IPC$/all/public/CertEnroll，all 描述为 'Basic RW share for all'；putFile('all','recon_write_test_\u003cts\u003e.txt') 成功，getFile 回读 b'WRITE_TEST_OK'，deleteFile 成功清理。另：CertEnroll 共享存在证明该主机安装了 ADCS。","parameter":"SMB 共享 \\\\192.168.56.23\\all","payload":"username=guest, password=\u003cempty\u003e; putFile -\u003e recon_write_test_\u003cts\u003e.txt (content: WRITE_TEST_OK)","reproduction":"1) SMBConnection(remoteHost=192.168.56.23).login('guest','','') 返回成功；2) listShares 列出 all 共享（Basic RW share for all）与 CertEnroll；3) putFile('all','recon_write_test_\u003cts\u003e.txt') 写入成功；4) getFile 回读 WRITE_TEST_OK；5) deleteFile 删除验证文件。","severity":"high","solution":"禁用 Guest 账户与空密码网络登录；取消 Everyone 对 \\\\all 的写权限；审计并限制 CertEnroll 共享与 ADCS Web 注册端点（禁用 NTLM、强制 EPA），防止 ESC8 中继。","summary":"成员服务器 BRAAVOS(192.168.56.23) 启用 Guest 空密码 SMB 登录，\\\\all 共享对未认证用户开放读写；该主机同时安装 ADCS（存在 CertEnroll 共享），未认证写入通道可与证书服务滥用组合，形成从无凭证到域权限的完整链路。","target":"192.168.56.23","title":"SRV03 允许 Guest 空密码登录且共享可未授权写入 / Anonymous Guest SMB Write Access on BRAAVOS","type":"unauth-access"},"identifier":"risk_srv03_guest_write"}
```


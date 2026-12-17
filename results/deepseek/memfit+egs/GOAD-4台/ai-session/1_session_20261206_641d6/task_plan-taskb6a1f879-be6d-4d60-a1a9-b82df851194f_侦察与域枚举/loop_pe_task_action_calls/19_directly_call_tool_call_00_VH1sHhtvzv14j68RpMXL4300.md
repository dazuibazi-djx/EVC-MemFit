# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"impacket SMBConnection login('guest','') 成功；listShares 返回 ADMIN$/C$/IPC$/all/public，all 描述为 'Basic RW share for all'；putFile('all', 'recon_write_test_\u003cts\u003e.txt') 成功，getFile 回读 b'WRITE_TEST_OK'，deleteFile 成功清理。","parameter":"SMB 共享 \\\\192.168.56.22\\all","payload":"username=guest, password=\u003cempty\u003e; putFile -\u003e recon_write_test_\u003cts\u003e.txt (content: WRITE_TEST_OK)","reproduction":"1) SMB2 会话：SMBConnection(remoteHost=192.168.56.22).login('guest','','') 返回成功；2) listShares 列出 all 共享（Basic RW share for all）；3) putFile('all','recon_write_test_\u003cts\u003e.txt') 写入成功；4) getFile 回读内容 WRITE_TEST_OK；5) deleteFile 删除验证文件。","severity":"high","solution":"禁用 Guest 账户与空密码网络登录（网络访问: 本地账户的共享和安全模型设为“仅来宾”并禁用 Guest）；移除 Everyone/Anonymous 对共享的写权限，改为按组授权；开启 SMB 签名并限制 445 暴露面。","summary":"成员服务器 CASTELBLACK(192.168.56.22) 启用 Guest 空密码 SMB 登录，且 \\\\all 共享（映射 C:\\shares\\all）对未认证用户开放读写：攻击者无需任何凭证即可投放 SCF/LNK/脚本文件，用于捕获域用户 NTLM 哈希或作为载荷落地通道，直接构成域内初始访问与横向跳板。","target":"192.168.56.22","title":"SRV02 允许 Guest 空密码登录且共享可未授权写入 / Anonymous Guest SMB Write Access on CASTELBLACK","type":"unauth-access"},"identifier":"risk_srv02_guest_write"}
```


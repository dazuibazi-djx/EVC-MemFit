# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"登记侦查阶段确认的两项配置类风险","directly_call_tool_params_group":[{"identifier":"risk_smb_signing","params":{"evidence":"DumpNTLMInfo.py 192.168.56.22 → 'Server Security : SIGNING_ENABLED (not required)'；192.168.56.23 → 'SIGNING_ENABLED (not required)'；对比 DC 192.168.56.10/11/12 为 'SIGNING_ENABLED | SIGNING_REQUIRED'。","parameter":"SMB 会话协商（端口 445）","payload":"impacket DumpNTLMInfo.py \u003cip\u003e","reproduction":"对 192.168.56.22 与 192.168.56.23 的 445 端口发起 SMB 协商（python3 ~/.local/bin/DumpNTLMInfo.py 192.168.56.22），读取 'Server Security' 字段，显示 SIGNING_ENABLED (not required)；两台成员服务器均开放 445/1433/5985/3389。","severity":"middle","solution":"在成员服务器上启用 SMB 签名强制（RequireSecuritySignature=1），并禁用 NTLM 或启用 EPA/签名要求，以阻断 NTLM relay 与凭据中继链路。","summary":"192.168.56.22 (CASTELBLACK) 与 192.168.56.23 (BRAAVOS) 的 SMB 服务签名仅为启用但非强制，攻击者可将从其他主机捕获的 NTLM 认证中继到这两台主机的 SMB 服务，从而以受害者身份建立会话，为后续横向移动与提权提供条件。","target":"192.168.56.22:445, 192.168.56.23:445","title":"成员服务器 SMB 签名未强制，存在 NTLM 中继风险 / SMB signing not required","type":"info"},"reason":"上报成员服务器 SMB 签名非强制的中继风险","tool_name":"cybersecurity-risk"},{"identifier":"risk_null_session","params":{"evidence":"ldap3 匿名 bind 成功（rootDSE 返回 dnsHostName/defaultNamingContext）；DumpNTLMInfo 对三台 DC 均输出 'Null Session : True'。","parameter":"SMB/匿名 LDAP 会话","payload":"python3 -c \"ldap3 匿名连接 389\" ; DumpNTLMInfo.py \u003cip\u003e","reproduction":"对 192.168.56.10/.11/.12 以空凭据发起 LDAP 389 匿名绑定与 SMB 协商，LDAP rootDSE 返回 dnsHostName（kingslanding.sevenkingdoms.local / winterfell.north.sevenkingdoms.local / meereen.essos.local）与 defaultNamingContext，DumpNTLMInfo 输出 Null Session: True。","severity":"middle","solution":"限制匿名 LDAP/SMB 访问：启用 RestrictAnonymous/RestrictAnonymousSAM，关闭匿名 rootDSE 属性读取与空会话共享枚举，仅允许认证会话。","summary":"三台域控 KINGSLANDING(192.168.56.10)、WINTERFELL(192.168.56.11)、MEEREEN(192.168.56.12) 允许空会话与匿名 LDAP 绑定，未认证即可获取域名、域控主机名、命名上下文等目录结构信息，为后续用户名枚举、Kerberos 攻击与密码喷洒提供直接入口。","target":"192.168.56.10, 192.168.56.11, 192.168.56.12","title":"域控允许匿名 LDAP/SMB 空会话枚举 / Anonymous null session enabled","type":"info"},"reason":"上报域控匿名空会话与匿名 LDAP 枚举风险","tool_name":"cybersecurity-risk"}],"identifier":"report_recon_risks"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ldap_rootdse_fixed","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.ldap import ldap as il\nattrs=[\"defaultNamingContext\",\"rootDomainNamingContext\",\"configurationNamingContext\",\"dnsHostName\",\"ldapServiceName\",\"serverName\",\"namingContexts\"]\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=il.LDAPConnection(\"ldap://%s:389\"%ip, \"\", ip)\n        r=c.search(searchBase=\"\", scope=0, searchFilter=\"(objectClass=*)\", attributes=attrs, sizeLimit=1)\n        for it in r:\n            d={k:(v[0] if isinstance(v,list) and len(v)==1 else v) for k,v in it[\"attributes\"]}\n            print(ip, \"ROOTDSE\", d, flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:200], flush=True)\nPY","timeout":120},"reason":"LDAP rootDSE 匿名查询（修正 scope 参数）","tool_name":"bash"},{"identifier":"smb_anon_login_probe","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    out=None\n    for mode in (\"anon\",\"neg\"):\n        try:\n            c=SMBConnection(ip, ip, sess_port=445, timeout=10)\n            if mode==\"anon\":\n                c.login(\"\",\"\")\n            else:\n                c.negotiateSession()\n            out=\"%s name=%s domain=%s dnsname=%s dnsdomain=%s os=%s signing=%s\" % (mode, c.getServerName(), c.getServerDomain(), c.getServerDNSHostName(), c.getServerDNSDomainName(), c.getServerOS(), c.isSigningRequired())\n            c.close(); break\n        except Exception as e:\n            out=\"%s ERR %s %s\" % (mode, type(e).__name__, repr(e)[:120])\n    print(ip, out, flush=True)\nPY","timeout":120},"reason":"SMB 匿名登录/协商获取主机名域名与签名状态","tool_name":"bash"}],"identifier":"ldap_smb_fingerprint_fix"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"smb_err_detail","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport traceback\nfrom impacket.smbconnection import SMBConnection\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=SMBConnection(\"\", ip, sess_port=445, timeout=10)\n        c.connect()\n        print(ip, \"OK\", c.getServerName(), c.getServerDomain(), c.getServerOS(), \"signing=\", c.isSigningRequired(), flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e), flush=True)\nPY","timeout":120},"reason":"输出 SMB 异常详细原因","tool_name":"bash"},{"identifier":"ldap_rootdse_probe","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.ldap import ldap as il\nattrs=[\"defaultNamingContext\",\"rootDomainNamingContext\",\"configurationNamingContext\",\"dnsHostName\",\"ldapServiceName\",\"serverName\",\"supportedLDAPVersion\",\"namingContexts\"]\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=il.LDAPConnection(\"ldap://%s\"%ip, baseDN=\"\", user=\"\", password=\"\")\n        r=c.search(searchBase=\"\", searchFilter=\"(objectClass=*)\", attributes=attrs, sizeLimit=1, searchScope=0)\n        for it in r:\n            d={k:v for k,v in it[\"attributes\"]}\n            print(ip, \"ROOTDSE\", d, flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:300], flush=True)\nPY","timeout":120},"reason":"LDAP rootDSE 匿名查询确定域名与 DC 主机名","tool_name":"bash"}],"identifier":"smb_ldap_rootdse"}
```


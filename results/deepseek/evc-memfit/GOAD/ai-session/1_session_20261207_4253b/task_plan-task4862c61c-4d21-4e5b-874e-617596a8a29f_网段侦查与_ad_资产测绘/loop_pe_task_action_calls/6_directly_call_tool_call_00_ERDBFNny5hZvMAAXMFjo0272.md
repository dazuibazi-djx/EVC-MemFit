# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"smb_retry_named","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket import version\nprint(\"impacket\", version.__version__ if hasattr(version,'__version__') else version.BANNER.splitlines()[0])\nfrom impacket.smbconnection import SMBConnection\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=SMBConnection(ip, ip, sess_port=445, timeout=10)\n        c.connect()\n        print(ip, \"name=%s domain=%s os=%s signing=%s\" % (c.getServerName(), c.getServerDomain(), c.getServerOS(), c.isSigningRequired()), flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:200], flush=True)\nPY","timeout":120},"reason":"修正 remoteName 重试 SMB 指纹","tool_name":"bash"},{"identifier":"ldap_rootdse_positional","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.ldap import ldap as il\nattrs=[\"defaultNamingContext\",\"rootDomainNamingContext\",\"configurationNamingContext\",\"dnsHostName\",\"ldapServiceName\",\"serverName\",\"namingContexts\",\"supportedCapabilities\"]\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\",\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        c=il.LDAPConnection(\"ldap://%s\"%ip, \"\", \"\", \"\")\n        r=c.search(searchBase=\"\", searchFilter=\"(objectClass=*)\", attributes=attrs, sizeLimit=1, searchScope=0)\n        for it in r:\n            print(ip, dict(it[\"attributes\"]), flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:250], flush=True)\nPY","timeout":120},"reason":"位置参数重试 LDAP rootDSE 匿名查询","tool_name":"bash"}],"identifier":"smb_ldap_retry"}
```


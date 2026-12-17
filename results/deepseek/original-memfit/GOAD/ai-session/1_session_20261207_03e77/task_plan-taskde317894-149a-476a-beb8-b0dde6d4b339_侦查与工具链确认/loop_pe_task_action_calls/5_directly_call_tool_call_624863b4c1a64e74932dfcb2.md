# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"匿名 LDAP rootDSE 读取各主机域名与命名上下文","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY' 2\u003e\u00261 | grep -v CryptographyDeprecationWarning | grep -v 'from cryptography'\nimport ldap3\nfrom ldap3 import Server, Connection, ALL\nhosts=['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']\nfor ip in hosts:\n    print('='*60)\n    print('[LDAP rootDSE]', ip)\n    try:\n        s=Server(ip, port=389, get_info=ALL, connect_timeout=6)\n        c=Connection(s, auto_bind=True, receive_timeout=8)\n        i=s.info\n        print(' dnsHostName      :', getattr(i,'other',{}).get('dnsHostName'))\n        print(' defaultNamingCtx :', i.other.get('defaultNamingContext') if i.other else None)\n        print(' rootDomainNC     :', i.other.get('rootDomainNamingContext') if i.other else None)\n        print(' configurationNC  :', i.other.get('configurationNamingContext') if i.other else None)\n        print(' supportedLDAP    :', i.other.get('supportedLDAPVersion') if i.other else None)\n        print(' ldapServiceName  :', i.other.get('ldapServiceName') if i.other else None)\n        print(' anon bind        : OK')\n        c.unbind()\n    except Exception as e:\n        print(' LDAP ERR:', type(e).__name__, str(e)[:200])\nPY","timeout":120},"identifier":"ldap_rootdse_identify"}
```


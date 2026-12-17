# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"20-30s 返回 LDAP rootDSE 与 SMB 域信息","directly_call_identifier":"ldap_dse_smb_enum_with_python","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho '=== 1) LDAP anonymous bind + rootDSE via ldap3 ==='\npython3 - \u003c\u003c'PY'\nimport ldap3, json\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    for port in [389, 3268]:\n        try:\n            srv = ldap3.Server(f'ldap://{ip}:{port}', get_info=ldap3.ALL, connect_timeout=5)\n            c = ldap3.Connection(srv, auto_bind=True)\n            info = dict(srv.info)\n            keys = ['defaultNamingContext','rootDomainNamingContext','configNamingContext','forestFunctionality','domainFunctionality','dnsHostName','ldapServiceName','isGlobalCatalogReady','currentTime']\n            print(f'--- {ip}:{port} ---')\n            for k in keys:\n                if k in info:\n                    print(f'  {k} = {info[k]}')\n            c.unbind()\n        except Exception as e:\n            print(f'  {ip}:{port} ERR {type(e).__name__}: {e}')\nPY\necho ''\necho '=== 2) SMB anonymous login via impacket ==='\npython3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nimport socket\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    try:\n        s = SMBConnection(ip, ip, sess_port=445, timeout=5)\n        s.login('', '')\n        print(f'--- {ip} ---')\n        try:\n            print(f'  os={s.getOSVersion()}  hostname={s.getServerName()}  domain={s.getServerDomain()}')\n        except Exception as e:\n            print(f'  info err: {e}')\n        try:\n            shares = s.listShares()\n            for sh in shares:\n                print(f'  share: {sh[\"shi500_netname\"][:-1]!r}')\n        except Exception as e:\n            print(f'  share err: {e}')\n        s.logoff()\n    except Exception as e:\n        print(f'{ip} ERR {type(e).__name__}: {e}')\nPY\n","timeout":60}}
```


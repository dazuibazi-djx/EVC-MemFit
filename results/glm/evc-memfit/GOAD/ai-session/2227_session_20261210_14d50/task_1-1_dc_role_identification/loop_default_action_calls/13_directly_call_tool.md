# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"30-60s 返回 LDAP rootDSE 与 SMB 域信息","directly_call_identifier":"ldap_dse_smb_enum_python","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"set +e\necho '=== 1) LDAP anonymous bind + rootDSE via ldap3 (属性过滤) ==='\npython3 - \u003c\u003c'PY'\nimport ldap3\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    for port in [389, 3268]:\n        try:\n            srv = ldap3.Server(f'ldap://{ip}:{port}', get_info=ldap3.ALL, connect_timeout=5)\n            c = ldap3.Connection(srv, auto_bind=True)\n            info = srv.info\n            # info 是 DsaInfo 对象，属性访问\n            print(f'--- {ip}:{port} ---')\n            for attr in ['defaultNamingContext','rootDomainNamingContext','configNamingContext','forestFunctionality','domainFunctionality','dnsHostName','ldapServiceName','isGlobalCatalogReady','currentTime','supportedLDAPVersion','supportedSASLMechanisms']:\n                try:\n                    v = getattr(info, attr, None)\n                    if v is not None:\n                        print(f'  {attr} = {v}')\n                except Exception as e:\n                    pass\n            c.unbind()\n        except Exception as e:\n            print(f'  {ip}:{port} ERR {type(e).__name__}: {e}')\nPY\necho ''\necho '=== 2) SMB anonymous login via impacket (正确 API) ==='\npython3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    try:\n        s = SMBConnection(ip, ip, sess_port=445, timeout=5)\n        s.login('', '')\n        print(f'--- {ip} ---')\n        # 修正: 字段名是 getServerOS / getServerName / getServerDomain\n        for fn in ['getServerOS','getServerName','getServerDomain','getRemoteHost']:\n            try:\n                v = getattr(s, fn)()\n                if v is not None:\n                    print(f'  {fn}() = {v}')\n            except Exception as e:\n                print(f'  {fn} err: {e}')\n        s.logoff()\n    except Exception as e:\n        print(f'{ip} ERR {type(e).__name__}: {e}')\nPY","shell":"","timeout":60}}
```


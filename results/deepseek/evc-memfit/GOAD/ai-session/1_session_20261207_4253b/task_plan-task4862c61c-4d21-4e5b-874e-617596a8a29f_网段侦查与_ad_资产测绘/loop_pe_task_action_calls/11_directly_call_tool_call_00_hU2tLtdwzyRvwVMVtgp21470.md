# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"ldap_rootdse_vals","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.ldap import ldap as il\nattrs=[\"defaultNamingContext\",\"rootDomainNamingContext\",\"configurationNamingContext\",\"dnsHostName\",\"ldapServiceName\",\"namingContexts\"]\nfor ip in [\"192.168.56.10\",\"192.168.56.11\",\"192.168.56.12\"]:\n    try:\n        c=il.LDAPConnection(\"ldap://%s:389\"%ip, \"\", ip)\n        r=c.search(searchBase=\"\", scope=0, searchFilter=\"(objectClass=*)\", attributes=attrs, sizeLimit=1)\n        for it in r:\n            vals=it[\"attributes\"].get(\"vals\",{})\n            print(ip, \"ROOTDSE\", {k:(v[0] if isinstance(v,list) and len(v)==1 else v) for k,v in vals.items()}, flush=True)\n        c.close()\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:200], flush=True)\nPY","timeout":90},"reason":"修正 vals 解析，获取 rootDSE 域名上下文","tool_name":"bash"},{"identifier":"nbns_hostname_22_23","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket, struct\n\ndef nbns_status(ip, timeout=4):\n    tid=b'\\x12\\x34'\n    # NBNS node status request for '*' wildcard\n    q=b'\\x20CKAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA\\x00\\x21\\x00\\x01'\n    pkt=tid+b'\\x00\\x00'+b'\\x00\\x01'+b'\\x00\\x00'+b'\\x00\\x00'+b'\\x00\\x00'+q\n    s=socket.socket(socket.AF_INET, socket.SOCK_DGRAM); s.settimeout(timeout)\n    s.sendto(pkt,(ip,137))\n    data,_=s.recvfrom(2048)\n    s.close()\n    # parse names from answer section\n    names=[]\n    i=56\n    while i \u003c len(data):\n        try:\n            ln=data[i]\n            if ln==0: break\n            name=data[i+1:i+1+ln].decode('ascii','ignore').strip()\n            i+=1+ln\n            if i+1\u003e=len(data): break\n            flags=struct.unpack('\u003eH', data[i:i+2])[0]; i+=2\n            names.append((name, hex(flags)))\n        except Exception: break\n    return names\n\nfor ip in [\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        print(ip, \"NBNS\", nbns_status(ip), flush=True)\n    except Exception as e:\n        print(ip, \"NBNS ERR\", type(e).__name__, repr(e)[:120], flush=True)\nPY","timeout":60},"reason":"NBNS 节点状态查询获取 .22/.23 主机名与工作组","tool_name":"bash"}],"identifier":"rootdse_and_nbns"}
```


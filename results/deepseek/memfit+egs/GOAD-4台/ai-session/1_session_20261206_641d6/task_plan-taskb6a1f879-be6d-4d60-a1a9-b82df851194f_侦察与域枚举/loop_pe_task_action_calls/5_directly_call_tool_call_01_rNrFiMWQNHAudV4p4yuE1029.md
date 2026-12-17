# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport dns.resolver, dns.query, dns.zone\nfor ns in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    print('='*20, 'DNS @', ns)\n    r=dns.resolver.Resolver(configure=False)\n    r.nameservers=[ns]; r.timeout=3; r.lifetime=6\n    for qname,qtype in [('sevenkingdoms.local','SOA'),('north.sevenkingdoms.local','SOA'),('essos.local','SOA'),('_ldap._tcp.dc._msdcs.sevenkingdoms.local','SRV')]:\n        try:\n            ans=r.resolve(qname,qtype)\n            print(f'  {qname} {qtype} -\u003e', [str(x) for x in ans][:3])\n        except Exception as e:\n            print(f'  {qname} {qtype} ERR {type(e).__name__}: {e}')\n    for ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n        try:\n            print('  PTR', ip, '-\u003e', str(r.resolve_address(ip, lifetime=4)))\n        except Exception as e:\n            print('  PTR', ip, 'ERR', type(e).__name__)\nPY","timeout":120},"identifier":"dns_python_srv_probe"}
```


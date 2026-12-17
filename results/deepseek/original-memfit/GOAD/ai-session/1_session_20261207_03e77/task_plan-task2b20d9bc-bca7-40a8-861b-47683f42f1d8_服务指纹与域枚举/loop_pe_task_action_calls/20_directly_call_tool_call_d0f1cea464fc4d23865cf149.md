# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修正后获取信任方向与 TCP135 共享枚举","directly_call_tool_params_group":[{"identifier":"trust_ex_fix","params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/lsa9.py \u003c\u003c'PY'\nfrom impacket.dcerpc.v5 import transport, lsad\ndef dec(v):\n    if isinstance(v,(bytes,bytearray)): return v.decode('utf-16-le','ignore').rstrip('\\x00')\n    return v\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12']:\n    print('='*66); print('[LSA]', ip)\n    t=transport.SMBTransport(ip,445,r'\\lsarpc','','','')\n    d=t.get_dce_rpc(); d.connect(); d.bind(lsad.MSRPC_UUID_LSAD)\n    ph=lsad.hLsarOpenPolicy2(d, 0x00000001)['PolicyHandle']\n    r=lsad.hLsarEnumerateTrustedDomainsEx(d, ph)\n    eb=r['EnumerationBuffer']\n    print(' entries=%d' % eb['Entries'])\n    arr=eb['EnumerationBuffer']\n    for i in range(eb['Entries']):\n        x=arr[i]\n        print('   name=%-14s direction=%s type=%s attrs=0x%x forest=%s' % (dec(x['Name']), x['TrustDirection'], x['TrustType'], x['TrustAttributes'], dec(x['DnsForestName']) if 'DnsForestName' in x.fields else ''))\nPY\npython3 /tmp/goad/lsa9.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":240},"reason":"修正数组访问后获取信任方向/类型/属性","tool_name":"bash"},{"identifier":"srvsvc_tcp_fix","params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/shares3.py \u003c\u003c'PY'\nfrom impacket.dcerpc.v5 import transport, srvs\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    print('='*66); print('[SRVSVC/TCP135]', ip)\n    try:\n        t=transport.TCPTransport(ip, 135)\n        d=t.get_dce_rpc(); d.connect(); d.bind(srvs.MSRPC_UUID_SRVS)\n        resp=srvs.hNetrShareEnum(d, 1, srvs.LP_SHARE_INFO_1)\n        print(' NetShareEnum: OK')\n        for e in resp['InfoStruct']['ShareInfo']['Level1']['Buffer']:\n            print('   share: %-16s type=%s remark=%s' % (e['shi1_netname'].rstrip('\\x00'), e['shi1_type'], e['shi1_remark'].rstrip('\\x00')))\n    except Exception as e:\n        print(' ERR: %s %s' % (type(e).__name__, str(e)[:130]))\nPY\npython3 /tmp/goad/shares3.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":240},"reason":"修正 TCPTransport 参数后经 TCP135 枚举共享","tool_name":"bash"}],"identifier":"trust_ex_and_tcp_shares_fix"}
```


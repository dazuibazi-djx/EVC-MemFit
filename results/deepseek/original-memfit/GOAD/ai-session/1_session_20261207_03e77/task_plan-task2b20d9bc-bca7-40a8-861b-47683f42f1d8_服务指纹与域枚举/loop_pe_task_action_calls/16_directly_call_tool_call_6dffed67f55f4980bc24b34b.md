# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"正确解析 DC02 LSA 域信息与信任域列表","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/lsa5.py \u003c\u003c'PY'\nfrom impacket.dcerpc.v5 import transport, lsad\ndef dec(v):\n    if isinstance(v,(bytes,bytearray)):\n        return v.decode('utf-16-le','ignore').rstrip('\\x00')\n    return v\nip='192.168.56.11'\nt=transport.SMBTransport(ip,445,r'\\lsarpc','','','')\nd=t.get_dce_rpc(); d.connect(); d.bind(lsad.MSRPC_UUID_LSAD)\nph=lsad.hLsarOpenPolicy2(d, 0x00000001)['PolicyHandle']\nprint('== PolicyPrimaryDomainInfo ==')\ntry:\n    pi=lsad.hLsarQueryInformationPolicy2(d, ph, 3)['PolicyInformation']['PolicyPrimaryDomainInfo']\n    print(' name=%s sid=%s' % (dec(pi['DomainName']), pi['DomainSid'].formatCanonical() if pi['DomainSid'] else ''))\nexcept Exception as e: print(' ERR', type(e).__name__, str(e)[:120])\nprint('== PolicyDnsDomainInfo ==')\ntry:\n    pi=lsad.hLsarQueryInformationPolicy2(d, ph, 12)['PolicyInformation']['PolicyDnsDomainInfo']\n    print(' dnsDomain=%s dnsForest=%s netbios=%s sid=%s' % (dec(pi['DnsDomainName']), dec(pi['DnsForestName']), dec(pi['DomainName']), pi['DomainSid'].formatCanonical() if pi['DomainSid'] else ''))\nexcept Exception as e: print(' ERR', type(e).__name__, str(e)[:120])\nprint('== LsarEnumerateTrustedDomains ==')\ntry:\n    td=lsad.hLsarEnumerateTrustedDomains(d, ph)\n    eb=td['EnumerationBuffer']\n    print(' entries:', eb['Entries'])\n    infos=eb['Information']\n    for i in range(eb['Entries']):\n        x=infos[i]\n        print('  trust: name=%s sid=%s' % (dec(x['Name']), x['Sid'].formatCanonical() if x['Sid'] else ''))\nexcept Exception as e: print(' ERR', type(e).__name__, str(e)[:160])\nPY\npython3 /tmp/goad/lsa5.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":180},"identifier":"lsa_parse_dc02"}
```


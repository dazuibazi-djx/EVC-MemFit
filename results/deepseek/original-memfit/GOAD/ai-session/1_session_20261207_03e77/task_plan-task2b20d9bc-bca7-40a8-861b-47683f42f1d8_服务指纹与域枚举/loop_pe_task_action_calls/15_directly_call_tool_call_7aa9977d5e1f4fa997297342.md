# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"打印 DC02 LSA 策略信息与信任域响应结构","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/lsa4.py \u003c\u003c'PY'\nfrom impacket.dcerpc.v5 import transport, lsad\nip='192.168.56.11'\nt=transport.SMBTransport(ip,445,r'\\lsarpc','','','')\nd=t.get_dce_rpc(); d.connect(); d.bind(lsad.MSRPC_UUID_LSAD)\nph=lsad.hLsarOpenPolicy2(d, 0x00000001)['PolicyHandle']\nprint('policy handle OK')\nfor cls in [1,2,3,5,12]:\n    try:\n        info=lsad.hLsarQueryInformationPolicy2(d, ph, cls)\n        print('=== PolicyClass %d ===' % cls)\n        pi=info['PolicyInformation']\n        print(' keys:', list(pi.fields.keys()))\n        print(' value:', str(pi)[:600])\n    except Exception as e:\n        print('class %d ERR %s %s' % (cls, type(e).__name__, str(e)[:120]))\ntry:\n    td=lsad.hLsarEnumerateTrustedDomains(d, ph)\n    eb=td['EnumerationBuffer']\n    print('=== TrustedDomains ===')\n    print(' keys:', list(eb.fields.keys()) if hasattr(eb,'fields') else type(eb))\n    print(' value:', str(eb)[:600])\nexcept Exception as e:\n    print('trusts ERR %s %s' % (type(e).__name__, str(e)[:160]))\nPY\npython3 /tmp/goad/lsa4.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":180},"identifier":"lsa_structure_dc02"}
```


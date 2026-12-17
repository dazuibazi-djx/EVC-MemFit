# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"dns_per_dc_zone","params":{"accepted-exit-codes":"0","command":"echo '== .10 sevenkingdoms.local =='; dig +short +time=3 +tries=1 @192.168.56.10 kingslanding.sevenkingdoms.local A; dig +short +time=3 +tries=1 @192.168.56.10 sevenkingdoms.local A; dig +short +time=3 +tries=1 @192.168.56.10 _ldap._tcp.dc._msdcs.sevenkingdoms.local SRV; echo '== .11 north =='; dig +short +time=3 +tries=1 @192.168.56.11 winterfell.north.sevenkingdoms.local A; dig +short +time=3 +tries=1 @192.168.56.11 _ldap._tcp.dc._msdcs.north.sevenkingdoms.local SRV; echo '== .12 essos =='; dig +short +time=3 +tries=1 @192.168.56.12 meereen.essos.local A; dig +short +time=3 +tries=1 @192.168.56.12 _ldap._tcp.dc._msdcs.essos.local SRV; echo '== PTR via .10/.11/.12 =='; for ip in 192.168.56.22 192.168.56.23; do for dc in 192.168.56.10 192.168.56.11 192.168.56.12; do printf '%s @%s -\u003e ' $ip $dc; dig +short +time=2 +tries=1 @$dc -x $ip; done; done","timeout":120},"reason":"按域名逐 DC 验证 DNS 解析与 SRV 记录","tool_name":"bash"},{"identifier":"smb1_hostname_22_23","params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket import smb\nfor ip in [\"192.168.56.22\",\"192.168.56.23\"]:\n    try:\n        s=smb.SMB(\"*SMBSERVER\", ip, sess_port=445, timeout=10)\n        s.connect()\n        try:\n            s.negotiate_session()\n        except Exception as e:\n            pass\n        print(ip, \"SMB1 name=\", s.get_server_name() if hasattr(s,'get_server_name') else 'n/a', \"signing=\", s.is_signing_required() if hasattr(s,'is_signing_required') else 'n/a', flush=True)\n    except Exception as e:\n        print(ip, \"ERR\", type(e).__name__, repr(e)[:150], flush=True)\nPY","timeout":90},"reason":"尝试 SMB1 协商获取 .22/.23 主机名","tool_name":"bash"}],"identifier":"dns_and_smb1_probe"}
```


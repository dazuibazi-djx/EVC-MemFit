# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request\nfor u in [\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Leaked-Databases/rockyou.txt.tar.gz',\n 'https://raw.githubusercontent.com/brannondorsey/naive-hashcat/releases/download/data/rockyou.txt',\n]:\n    try:\n        r=urllib.request.urlopen(u,timeout=30)\n        print(u,'OK',r.headers.get('Content-Length'))\n        if 'rockyou' in u:\n            open('/tmp/rockyou.txt','wb').write(r.read())\n            print('saved /tmp/rockyou.txt')\n    except Exception as e:\n        print(u,'ERR',e)\nEOF\nls -la /tmp/rockyou.txt 2\u003e/dev/null","timeout":180},"identifier":"download_rockyou"}
```


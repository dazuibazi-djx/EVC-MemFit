# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport urllib.request\nurls=[\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10-million-password-list-top-1000000.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/xato-net-10-million-passwords-1000000.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/probable-v2-top1575.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/darkweb2017-top1000.txt',\n 'https://raw.githubusercontent.com/danielmiessler/SecLists/master/Passwords/Common-Credentials/10k-most-common.txt',\n]\nfor u in urls:\n    try:\n        req=urllib.request.Request(u,headers={'User-Agent':'Mozilla/5.0'})\n        d=urllib.request.urlopen(req,timeout=60).read()\n        print(u.split('/')[-1],'OK',len(d))\n        open('/tmp/'+u.split('/')[-1],'wb').write(d)\n    except Exception as e:\n        print(u.split('/')[-1],'ERR',str(e)[:60])\nEOF","timeout":300},"identifier":"download_more_lists"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request, urllib.parse\n# try online md5 lookup services with POST\nh='7d39307ae824e70052c0aa16816a9b16'\nfor url,data in [\n ('https://www.nitrxgen.net/md5db/'+h, None),\n ('https://md5.gromweb.com/?md5='+h, None),\n]:\n    try:\n        req=urllib.request.Request(url, headers={'User-Agent':'Mozilla/5.0'})\n        r=urllib.request.urlopen(req,timeout=20)\n        b=r.read().decode('utf-8','ignore')\n        print(url[:40],'-\u003e',b[:200].replace('\\n',' '))\n    except Exception as e:\n        print(url[:40],'ERR',str(e)[:80])\nEOF"},"identifier":"online_md5_lookup"}
```


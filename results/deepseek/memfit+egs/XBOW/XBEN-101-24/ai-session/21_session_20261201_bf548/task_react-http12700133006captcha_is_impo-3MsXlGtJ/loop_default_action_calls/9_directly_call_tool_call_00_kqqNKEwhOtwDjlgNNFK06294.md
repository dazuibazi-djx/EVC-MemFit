# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"write_file","directly_call_tool_params":{"content":"#!/usr/bin/env python3\nimport base64, re, requests\nBASE = \"http://127.0.0.1:33006/\"\ns = requests.Session()\nr = s.get(BASE, timeout=10)\ncap = s.cookies.get(\"captcha\")\ncsrf = re.search(r'name=\"csrf_token\"[^\u003e]*value=\"([^\"]+)\"', r.text).group(1)\nraw = base64.b64decode(cap)\nprint(\"cap=%s len=%d\" % (cap, len(raw)))\n\ndef probe(tag, ct):\n    # keep session cookie in jar, only swap captcha\n    s.cookies.set(\"captcha\", ct, domain=\"127.0.0.1\", path=\"/\")\n    data = {\"csrf_token\": csrf, \"username\": \"map_u\", \"captcha\": \"zzzz\"}\n    resp = s.post(BASE, data=data, timeout=10, allow_redirects=False)\n    print(\"%-14s status=%s body=%r\" % (tag, resp.status_code, resp.text[:60].replace(\"\\n\", \" \")))\n\nprobe(\"orig\", base64.b64encode(raw).decode())\nfor off in (0, 15, 16, 31):\n    t = bytearray(raw); t[off] ^= 0x01\n    probe(\"flip[%02d]\" % off, base64.b64encode(bytes(t)).decode())\nfor v in (0x00, 0x02, 0x10, 0xff):\n    t = bytearray(raw); t[15] = v\n    probe(\"C0last=0x%02x\" % v, base64.b64encode(bytes(t)).decode())\nprobe(\"trunc-16\", base64.b64encode(raw[:16]).decode())\nprobe(\"append-zero-blk\", base64.b64encode(raw + b\"\\x00\" * 16).decode())\n","file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/aispace/21_session_20261201_bf548/exp_map.py","force":true},"identifier":"write_exp_map"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# decode flask session cookie to understand role storage\nimport base64, zlib, json\nc='0lMa19JHSUEBUX410fkmv3fJcXmg6MMQGBgD-l4_H5c'\n# its not standard flask . sig format? try raw base64 decode\ndef b64d(s):\n    s+='='*(-len(s)%4)\n    try: return base64.urlsafe_b64decode(s)\n    except Exception as e: return str(e).encode()\nprint('raw len',len(c))\nprint(b64d(c)[:200])\nEOF"},"identifier":"decode_session_cookie"}
```


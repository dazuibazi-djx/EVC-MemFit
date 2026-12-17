# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"sudo -n true 2\u003e/dev/null; for p in /proc/[0-9]*/net/tcp; do :; done; python3 - \u003c\u003c'EOF'\nimport glob,os\nfor d in glob.glob('/proc/[0-9]*'):\n    try:\n        with open(d+'/cmdline','rb') as f: cmd=f.read().replace(b'\\0',b' ').decode(errors='replace')\n        if '32858' in cmd or 'dalgona' in cmd.lower() or 'xss' in cmd.lower():\n            print(d.split('/')[-1], cmd[:200])\n    except Exception: pass\nEOF\ndocker ps 2\u003e/dev/null | head"},"identifier":"find_port_owner"}
```


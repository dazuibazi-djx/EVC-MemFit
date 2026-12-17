# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"换用会记录对端地址与数据的自定义 TCP 监听器, 并先用本机自测确认日志落盘","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\npkill -f 'http.server 9001' 2\u003e/dev/null || true\nsleep 0.3\ncat \u003e /tmp/oobd.py \u003c\u003c'PYEOF'\nimport socket, time, sys, os\np=int(sys.argv[1]); path=sys.argv[2]\ns=socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR,1); s.bind(('0.0.0.0',p)); s.listen(50)\nf=open(path,'a',buffering=1)\nf.write(f\"LISTEN port={p}\\n\"); f.flush(); os.fsync(f.fileno())\nwhile True:\n    c,a=s.accept()\n    try:\n        c.settimeout(2); data=c.recv(4096)\n    except Exception as e:\n        data=repr(e).encode()\n    f.write(f\"{time.strftime('%H:%M:%S')} peer={a[0]}:{a[1]} data={data!r}\\n\"); f.flush(); os.fsync(f.fileno())\n    try:\n        c.send(b\"HTTP/1.1 200 OK\\r\\nContent-Length: 2\\r\\n\\r\\nOK\")\n    except Exception: pass\n    c.close()\nPYEOF\nrm -f /tmp/oob_events.log\nnohup python3 /tmp/oobd.py 9001 /tmp/oob_events.log \u003e /tmp/oobd.err 2\u003e\u00261 \u0026\nsleep 1\necho '=== listener events after start ==='\ncat /tmp/oob_events.log\necho '=== host selftest ==='\npython3 -c 'import socket;s=socket.socket();s.settimeout(3);s.connect((\"172.18.0.1\",9001));s.send(b\"HOST-SELFTEST\");s.close()' \u0026\u0026 echo 'host connect ok'\nsleep 0.5\ncat /tmp/oob_events.log\necho '=== listener stderr ==='\ncat /tmp/oobd.err","timeout":60},"identifier":"oob_listener_v2"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"再启动一个裸 TCP 日志监听 127.0.0.1:8889，兼容 /dev/tcp 与 nc 外带方式","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e \"$HOME/aispace_listen/raw_srv.py\" \u003c\u003c'PY'\nimport socket, threading\ns=socket.socket(); s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)\ns.bind((\"127.0.0.1\",8889)); s.listen(20)\nprint(\"raw listening 8889\", flush=True)\ndef h(c):\n    data=b\"\"\n    try:\n        c.settimeout(5)\n        while True:\n            b=c.recv(65536)\n            if not b: break\n            data+=b\n    except Exception: pass\n    with open('/tmp/raw_8889.txt','ab') as f:\n        f.write(data+b\"\\n---\\n\")\n    try: c.close()\n    except Exception: pass\nwhile True:\n    c,_=s.accept()\n    threading.Thread(target=h,args=(c,),daemon=True).start()\nPY\npkill -f raw_srv.py 2\u003e/dev/null; sleep 0.2\nrm -f /tmp/raw_8889.txt\nnohup python3 \"$HOME/aispace_listen/raw_srv.py\" \u003e/tmp/raw_srv.log 2\u003e\u00261 \u0026\nsleep 1\nss -ltn 2\u003e/dev/null | grep -E '8888|8889' || echo NO_LISTEN","timeout":20},"identifier":"start_raw_listener"}
```


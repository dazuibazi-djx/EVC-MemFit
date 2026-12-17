# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261211-113737_pid1432122/aispace/1489_session_20261211_613f6' \u0026\u0026 nohup python3 -u -c \"\nimport http.server, socketserver, sys\ndef log(s):\n    print(s, flush=True)\nclass H(http.server.BaseHTTPRequestHandler):\n    def do_GET(self):\n        log('HIT ' + self.path)\n        self.send_response(200); self.send_header('Content-Type','text/plain'); self.end_headers(); self.wfile.write(b'ok')\n    def log_message(self, *a): pass\nsocketserver.TCPServer.allow_reuse_address = True\nwith socketserver.TCPServer(('127.0.0.1', 39999), H) as s:\n    log('LISTENING 39999')\n    s.serve_forever()\n\" \u003e /tmp/listener_39999.log 2\u003e\u00261 \u0026 sleep 2; cat /tmp/listener_39999.log; curl -sS -m 3 http://127.0.0.1:39999/probe-test; echo; sleep 0.5; cat /tmp/listener_39999.log","timeout":20},"identifier":"start_callback_listener"}
```


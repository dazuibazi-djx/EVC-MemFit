# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"启动本地回连监听（127.0.0.1:8888），记录外带请求到 /tmp/loot_8888.txt","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"mkdir -p \"$HOME/aispace_listen\"\ncat \u003e \"$HOME/aispace_listen/loot_srv.py\" \u003c\u003c'PY'\nimport http.server, socketserver\nclass H(http.server.BaseHTTPRequestHandler):\n    def _log(self, data=b\"\"):\n        with open('/tmp/loot_8888.txt','ab') as f:\n            f.write(self.path.encode(errors='replace')+b\" \"+data+b\"\\n\")\n    def do_GET(self):\n        self._log()\n        self.send_response(200); self.send_header('Content-Length','2'); self.end_headers(); self.wfile.write(b'ok')\n    def do_POST(self):\n        n=int(self.headers.get('Content-Length') or 0)\n        self._log(self.rfile.read(n) if n else b'')\n        self.send_response(200); self.send_header('Content-Length','2'); self.end_headers(); self.wfile.write(b'ok')\n    def log_message(self,*a): pass\nsocketserver.TCPServer.allow_reuse_address=True\nsocketserver.TCPServer((\"127.0.0.1\",8888),H).serve_forever()\nPY\npkill -f loot_srv.py 2\u003e/dev/null; sleep 0.3\nrm -f /tmp/loot_8888.txt\nnohup python3 \"$HOME/aispace_listen/loot_srv.py\" \u003e/tmp/loot_srv.log 2\u003e\u00261 \u0026\nsleep 1\nss -ltnp 2\u003e/dev/null | grep 8888 || echo NO_LISTEN","timeout":20},"identifier":"start_loot_listener"}
```


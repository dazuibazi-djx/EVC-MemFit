# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"nohup python3 -c '\nimport http.server, socketserver, datetime\nclass H(http.server.BaseHTTPRequestHandler):\n    def do_GET(self):\n        with open(\"/tmp/fetch_log.txt\",\"a\") as f:\n            f.write(f\"{datetime.datetime.now()} GET {self.path} HDRS={dict(self.headers)}\\n\")\n        body=b\"print(1)\"\n        self.send_response(200)\n        self.send_header(\"Content-Type\",\"text/plain\")\n        self.send_header(\"Content-Length\",str(len(body)))\n        self.end_headers()\n        self.wfile.write(body)\n    def log_message(self,*a): pass\nsocketserver.TCPServer.allow_reuse_address=True\nsocketserver.TCPServer((\"0.0.0.0\",9999),H).serve_forever()\n' \u003e /tmp/listener.out 2\u003e\u00261 \u0026\nsleep 1\ncurl -s http://127.0.0.1:9999/selftest\necho\nip -4 addr show | grep inet","timeout-seconds":15},"identifier":"start_listener_9999"}
```


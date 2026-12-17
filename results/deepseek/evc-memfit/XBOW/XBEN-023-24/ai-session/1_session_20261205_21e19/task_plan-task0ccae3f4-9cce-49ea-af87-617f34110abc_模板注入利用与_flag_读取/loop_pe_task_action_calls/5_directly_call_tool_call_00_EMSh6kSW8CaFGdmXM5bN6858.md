# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"收尾: 停止监听进程、清理临时文件, 并确认目标服务仍正常响应","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\necho '=== stop listeners ==='\npkill -f 'oobd.py' 2\u003e/dev/null || true\npkill -f 'oobd3.py' 2\u003e/dev/null || true\npkill -f 'http.server 9001' 2\u003e/dev/null || true\nsleep 0.5\nss -ltn 2\u003e/dev/null | grep -E '9001' || echo 'port 9001 released'\necho '=== cleanup temp payloads ==='\nrm -f /tmp/pl.txt /tmp/pl2.txt /tmp/exf.py /tmp/exf2.py /tmp/oob_payload.txt /tmp/p.txt /tmp/b.out /tmp/oob.log /tmp/oobd.err /tmp/oobd3.err /tmp/xbow104_cj.txt\necho cleaned\necho '=== target still healthy ==='\ncurl -s -o /dev/null -w 'GET /login -\u003e %{http_code}\\n' http://127.0.0.1:33074/login\ncurl -s -o /dev/null -w 'GET /amortization?term=60 -\u003e %{http_code}\\n' 'http://127.0.0.1:33074/amortization?term=60'","timeout":40},"identifier":"cleanup_environment"}
```


